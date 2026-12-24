package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	gosync "sync"
	"sync/atomic"
	"time"

	"github.com/apache/arrow-go/v18/arrow"
	"github.com/cloudquery/cloudquery-api-go/auth"
	"github.com/cloudquery/cloudquery-api-go/config"
	"github.com/cloudquery/cloudquery/cli/v6/internal/platform"
	"github.com/cloudquery/plugin-pb-go/managedplugin"
	"github.com/cloudquery/plugin-pb-go/pb/plugin/v3"
	"github.com/cloudquery/plugin-sdk/v4/schema"
	"github.com/ghodss/yaml"
	"github.com/rs/zerolog/log"
	"github.com/samber/lo"
	"github.com/schollz/progressbar/v3"
	"github.com/thoas/go-funk"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/cloudquery/cloudquery/cli/v6/internal/analytics"
	"github.com/cloudquery/cloudquery/cli/v6/internal/featureflags"
	"github.com/cloudquery/cloudquery/cli/v6/internal/specs/v0"
	"github.com/cloudquery/cloudquery/cli/v6/internal/tablenamechanger"
	"github.com/cloudquery/cloudquery/cli/v6/internal/transformer"
	"github.com/cloudquery/cloudquery/cli/v6/internal/transformerpipeline"
	"github.com/cloudquery/cloudquery/cli/v6/internal/utils"

	_ "embed"
)

type destinationsQueries struct {
	Query string   `yaml:"query"`
	Args  []string `yaml:"args"`
}

type tableQueries struct {
	Dependencies []string                         `yaml:"dependencies"`
	Description  string                           `yaml:"description"`
	Destinations []map[string]destinationsQueries `yaml:"destinations"`
}

var (
	//go:embed data/tables_queries.yml
	tablesQueriesString []byte
	tablesQueries       []map[string]tableQueries
)

func init() {
	if err := yaml.Unmarshal(tablesQueriesString, &tablesQueries); err != nil {
		panic(err)
	}
	for _, tableQueries := range tablesQueries {
		if len(tableQueries) != 1 {
			panic(fmt.Sprintf("expected 1 table query, got %d", len(tableQueries)))
		}
		tableQuery := lo.Values(tableQueries)[0]
		for _, destinationQuery := range tableQuery.Destinations {
			destinationPaths := lo.Keys(destinationQuery)
			if len(destinationPaths) != 1 {
				panic(fmt.Sprintf("expected 1 destination query, got %d", len(destinationPaths)))
			}
		}
	}
}

type v3source struct {
	client *managedplugin.Client
	spec   specs.Source

	// If true, source is running in docker and communicates
	// to a backend in the host system. It must replace localhost
	// with host.docker.internal.
	shouldReplaceLocalhost bool
}

type v3destination struct {
	client *managedplugin.Client
	spec   specs.Destination
}

type v3transformer struct {
	client *managedplugin.Client
	spec   specs.Transformer
}

type safeWriteClient struct {
	client grpc.ClientStreamingClient[plugin.Write_Request, plugin.Write_Response]
	mu     *gosync.Mutex
}

// It is not safe to call write.Send on the same stream in different goroutines
func (s safeWriteClient) Send(req *plugin.Write_Request) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.client.Send(req)
}

// It is also not safe to call CloseSend concurrently with SendMsg
func (s safeWriteClient) CloseAndRecv() (*plugin.Write_Response, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.client.CloseAndRecv()
}

func newSafeWriteClient(client grpc.ClientStreamingClient[plugin.Write_Request, plugin.Write_Response]) safeWriteClient {
	return safeWriteClient{client: client, mu: &gosync.Mutex{}}
}

type shard struct {
	num   int32
	total int32
}

type syncV3Options struct {
	source                    v3source
	destinations              []v3destination
	transformersByDestination map[string][]v3transformer
	backend                   *v3destination
	uid                       string
	noMigrate                 bool
	summaryLocation           string
	shard                     *shard
	cqColumnsNotNull          bool
	tableDurations            func() map[string]time.Duration
}

func syncConnectionV3(ctx context.Context, syncOptions syncV3Options) (syncErr error) {
	var (
		source                    = syncOptions.source
		destinations              = syncOptions.destinations
		transformersByDestination = syncOptions.transformersByDestination
		backend                   = syncOptions.backend
		uid                       = syncOptions.uid
		noMigrate                 = syncOptions.noMigrate
		summaryLocation           = syncOptions.summaryLocation
		shard                     = syncOptions.shard
		cqColumnsNotNull          = syncOptions.cqColumnsNotNull
	)

	skippedFromDeleteStale := make(map[string]bool)
	tablesForDeleteStale := make(map[string]bool)
	// the parent of each relation, so that delete-stale can skip the relation tree of a table that failed to write
	tableParents := make(map[string]string)

	sourceSpec := source.spec
	sourceClient := source.client
	destinationSpecs := make([]specs.Destination, len(destinations))
	destinationsClients := make([]*managedplugin.Client, len(destinations))
	for i := range destinations {
		destinationSpecs[i] = destinations[i].spec
		destinationsClients[i] = destinations[i].client
	}

	syncStartedEvent := analytics.SyncStartedEvent{
		Source:       sourceSpec,
		Destinations: destinationSpecs,
	}
	if shard != nil {
		syncStartedEvent.ShardNum = int(shard.num)
		syncStartedEvent.ShardTotal = int(shard.total)
	}
	analytics.TrackSyncStarted(ctx, invocationUUID.UUID, syncStartedEvent)
	var (
		syncTimeTook   time.Duration
		totalResources = int64(0)
		totals         = sourceClient.Metrics()
		statsPerTable  = utils.NewConcurrentMap[string, SyncRunTableProgressValue]()
		idCollector    = newIDCollector(ctx, sourceSpec.Path, destinationSpecs)
	)
	defer func() {
		// Platform-only syncs are external syncs: the platform emits the canonical
		// sync_run_completed once ingestion settles, so sending it here too would
		// double-count. See platform.OnlyPlatformDestinations.
		if platform.OnlyPlatformDestinations(destinationSpecs) {
			return
		}
		analytics.TrackSyncCompleted(ctx, invocationUUID.UUID, analytics.SyncFinishedEvent{
			SyncStartedEvent:  syncStartedEvent,
			Errors:            totals.Errors,
			Warnings:          totals.Warnings,
			Duration:          syncTimeTook,
			ResourceCount:     totalResources,
			AbortedDueToError: syncErr,
			IDSummaries:       idCollector.Summaries(),
		})
	}()

	// https://github.com/golang/go/issues/41087
	syncTime := time.Now().UTC().Truncate(time.Microsecond)
	sourceName := sourceSpec.Name
	if shard != nil {
		sourceName = fmt.Sprintf("%s_%d_%d", sourceName, shard.num, shard.total)
	}
	destinationStrings := make([]string, len(destinationsClients))
	for i := range destinationsClients {
		destinationStrings[i] = destinationSpecs[i].VersionString()
	}

	// Get all distinct transformer version strings
	transformerStrings := []string{}
	_transformerSet := make(map[string]struct{})
	for _, transformers := range transformersByDestination {
		for _, tf := range transformers {
			name := tf.spec.Name
			if _, ok := _transformerSet[name]; !ok {
				transformerStrings = append(transformerStrings, tf.spec.VersionString())
				_transformerSet[name] = struct{}{}
			}
		}
	}

	log.Info().Str("source", sourceSpec.VersionString()).Strs("destinations", destinationStrings).Strs("transformers", transformerStrings).Time("sync_time", syncTime).Msg("Start sync")
	defer log.Info().Str("source", sourceSpec.VersionString()).Strs("destinations", destinationStrings).Strs("transformers", transformerStrings).Time("sync_time", syncTime).Msg("End sync")

	variables := specs.Variables{
		Plugins: make(map[string]specs.PluginVariables),
	}
	sourcePbClient := plugin.NewPluginClient(sourceClient.Conn)
	destinationsPbClients := make([]plugin.PluginClient, len(destinationsClients))
	transformerPbClientsByDestination := map[string][]plugin.PluginClient{}
	for name, transformers := range transformersByDestination {
		for _, tf := range transformers {
			transformerPbClientsByDestination[name] = append(transformerPbClientsByDestination[name], plugin.NewPluginClient(tf.client.Conn))
		}
	}

	destinationTransformers := make([]*transformer.RecordTransformer, len(destinationsClients))
	backendPbClient := plugin.PluginClient(nil)
	syncGroupId := make([]string, len(destinationsClients))
	for i := range destinationsClients {
		destinationsPbClients[i] = plugin.NewPluginClient(destinationsClients[i].Conn)
		if destinationSpecs[i].SyncGroupId != "" {
			syncGroupId[i] = destinationSpecs[i].RenderedSyncGroupId(syncTime, uid)
		}
		destinationTransformers[i] = newDestinationRecordTransformer(destinationSpecs[i], sourceName, syncTime, syncGroupId[i], cqColumnsNotNull)
		connection := destinationsClients[i].ConnectionString()
		variables.Plugins[destinationSpecs[i].Name] = specs.PluginVariables{
			Connection: connection,
		}
	}
	if backend != nil {
		backendPbClient = plugin.NewPluginClient(backend.client.Conn)
		connection := backend.client.ConnectionString()
		variables.Plugins[backend.spec.Name] = specs.PluginVariables{
			Connection: connection,
		}
	}

	// initialize destinations first, so that their connections may be used as backends by the source
	destinationsSupportFlush := len(destinationSpecs) > 0
	for i, destinationSpec := range destinationSpecs {
		res, err := initPluginWithResponse(ctx, destinationsPbClients[i], destinationSpec.Spec, false, uid)
		if err != nil {
			if platform.IsInjectedDestination(destinationSpec.Name) {
				// Surface the platform's own message (e.g. an unsupported-version
				// 422) instead of the gRPC/plugin-sdk wrapper chain.
				return errors.New(platform.CleanInitError(err))
			}
			return fmt.Errorf("failed to init destination %v: %w", destinationSpec.Name, err)
		}
		destinationsSupportFlush = destinationsSupportFlush && res.SupportsFlush
	}
	backendSupportsFlush := false
	if backend != nil {
		res, err := initPluginWithResponse(ctx, backendPbClient, backend.spec.Spec, false, uid)
		if err != nil {
			return fmt.Errorf("failed to init backend %v: %w", backend.spec.Name, err)
		}
		backendSupportsFlush = res.SupportsFlush
	}
	for name, transformers := range transformersByDestination {
		for i, tf := range transformers {
			if err := initPlugin(ctx, transformerPbClientsByDestination[name][i], tf.spec.Spec, false, uid); err != nil {
				return fmt.Errorf("failed to init transformer %v: %w", tf.spec.Name, err)
			}
		}
	}

	isStateBackendEnabled := sourceSpec.BackendOptions != nil && sourceSpec.BackendOptions.TableName != ""

	// With checkpoints, the source sends its state on the sync stream and we persist it once the destinations commit
	// the records synced before it.
	var (
		stateWriter              plugin.PluginClient
		stateWriterSupportsFlush bool
		checkpointsEnabled       bool
	)
	if isStateBackendEnabled {
		var disabledReason string
		stateWriter, stateWriterSupportsFlush, disabledReason = checkpointOptions{
			backendConnection:       sourceSpec.BackendOptions.Connection,
			destinationNames:        lo.Map(destinationSpecs, func(spec specs.Destination, _ int) string { return spec.Name }),
			destinations:            destinationsPbClients,
			destinationsFlush:       destinationsSupportFlush,
			destinationTransformers: lo.SomeBy(lo.Values(transformersByDestination), func(ts []v3transformer) bool { return len(ts) > 0 }),
			backend:                 backendPbClient,
			backendFlush:            backendSupportsFlush,
		}.stateWriter()
		checkpointsEnabled = disabledReason == ""
		if checkpointsEnabled {
			log.Info().Str("source", sourceSpec.Name).Msg("Requesting state checkpoints, so the state is saved after destinations commit the records synced before it")
		} else {
			log.Info().Str("source", sourceSpec.Name).Str("reason", disabledReason).Msg("State checkpoints are off, so the source saves its state itself")
		}
	}

	// replace @@plugins.name.connection with the actual GRPC connection string from the client
	// NOTE: if this becomes a stable feature, it can move out of sync_v3 and into sync.go
	specBytes, err := json.Marshal(sourceSpec)
	if err != nil {
		return fmt.Errorf("failed to marshal source spec JSON before variable replacement: %w", err)
	}
	specBytesExpanded, err := specs.ReplaceVariables(string(specBytes), variables, source.shouldReplaceLocalhost)
	if err != nil {
		return fmt.Errorf("failed to replace variables: %w", err)
	}
	if err := json.Unmarshal([]byte(specBytesExpanded), &sourceSpec); err != nil {
		return fmt.Errorf("failed to unmarshal source spec JSON after variable replacement: %w", err)
	}

	if err = initPlugin(ctx, sourcePbClient, sourceSpec.Spec, false, uid); err != nil {
		return fmt.Errorf("failed to init source %v: %w", sourceSpec.Name, err)
	}

	writeClients := make([]writeClient, len(destinationsPbClients))
	writeClientsByName := map[string]writeClient{}
	flushingWriteClients := make([]*flushingWriteClient, 0, len(destinationsPbClients))
	for i := range destinationsPbClients {
		if destinationsSupportFlush {
			stream, err := destinationsPbClients[i].WriteStream(ctx)
			if err != nil {
				return err
			}
			client := newFlushingWriteClient(destinationSpecs[i].Name, stream)
			flushingWriteClients = append(flushingWriteClients, client)
			writeClients[i] = client
		} else {
			stream, err := destinationsPbClients[i].Write(ctx)
			if err != nil {
				return err
			}
			writeClients[i] = newSafeWriteClient(stream)
		}
		writeClientsByName[destinationSpecs[i].Name] = writeClients[i]
	}
	transformClientsByDestination := map[string][]plugin.Plugin_TransformClient{}
	for name, transformerPbClients := range transformerPbClientsByDestination {
		for _, transformerPbClient := range transformerPbClients {
			transformClient, err := transformerPbClient.Transform(ctx)
			if err != nil {
				return err
			}
			transformClientsByDestination[name] = append(transformClientsByDestination[name], transformClient)
		}
	}

	log.Info().Str("source", sourceSpec.VersionString()).Strs("destinations", destinationStrings).Msg("Start fetching resources")
	fmt.Printf("Starting sync for: %s -> %s\n", sourceSpec.VersionString(), destinationStrings)

	syncReq := &plugin.Sync_Request{
		Tables:              sourceSpec.Tables,
		SkipTables:          sourceSpec.SkipTables,
		SkipDependentTables: *sourceSpec.SkipDependentTables,
		DeterministicCqId:   sourceSpec.DeterministicCQID,
		WithErrorMessages:   true,
		SupportsCheckpoints: checkpointsEnabled,
	}
	if sourceSpec.BackendOptions != nil {
		syncReq.Backend = &plugin.Sync_BackendOptions{
			TableName:  sourceSpec.BackendOptions.TableName,
			Connection: sourceSpec.BackendOptions.Connection,
		}
	}
	if shard != nil {
		syncReq.Shard = &plugin.Sync_Request_Shard{
			Num:   shard.num,
			Total: shard.total,
		}
	}
	syncClient, err := sourcePbClient.Sync(ctx, syncReq)
	if err != nil {
		return err
	}

	bar := progressBar(noopProgressBar{})
	if !logConsole {
		bar = progressbar.NewOptions(-1,
			progressbar.OptionSetDescription("Syncing resources..."),
			progressbar.OptionSetItsString("resources"),
			progressbar.OptionShowIts(),
			progressbar.OptionSetElapsedTime(true),
			progressbar.OptionShowCount(),
			progressbar.OptionClearOnFinish(),
		)
	}

	// Read from the sync stream and write to all destinations.
	isComplete := int64(0)

	// Transformers can change table names. We need to keep track of table name changes
	// in case we do things that depend on table names.
	//
	// Note that transformers run per-destination, so we need to keep track of table name changes per-destination.
	tableNameChanger := tablenamechanger.New(destinationSpecs)

	// Note: we want to stop this errorgroup if ctx is cancelled, but we don't want to cancel ctx if gctx is cancelled.
	// gctx is always cancelled when the errorgroup returns, and this isn't necessarily an error.
	eg, gctx := errgroup.WithContext(ctx)
	pipelineByDestinationName := map[string]*transformerpipeline.TransformerPipeline{}

	// Each destination has its own transformer pipeline
	for i := range destinationsPbClients {
		destinationName := destinationSpecs[i].Name

		// Start a pipeline of transformers that will receive & transform the source records
		var (
			pipeline *transformerpipeline.TransformerPipeline
			err      error
		)
		pipeline, gctx, err = transformerpipeline.New(gctx, transformClientsByDestination[destinationName])
		if err != nil {
			return fmt.Errorf("failed to create transformer pipeline: %w", err)
		}
		err = pipeline.OnOutput(func(recordBytes []byte) error {
			wr := &plugin.Write_Request{
				Message: &plugin.Write_Request_Insert{
					Insert: &plugin.Write_MessageInsert{
						Record: recordBytes,
					},
				},
			}
			if err := writeClientsByName[destinationName].Send(wr); err != nil {
				return handleSendError(err, writeClientsByName[destinationName], "insert")
			}
			return nil
		})
		if err != nil {
			return fmt.Errorf("failed to create register pipeline output: %w", err)
		}
		eg.Go(pipeline.RunBlocking) // each transformer runs in its own goroutine
		pipelineByDestinationName[destinationName] = pipeline
	}

	var checkpoints *checkpointer
	if checkpointsEnabled {
		checkpoints = newCheckpointer(flushingWriteClients, lo.Values(pipelineByDestinationName), stateWriter, stateWriterSupportsFlush, sourceSpec.BackendOptions.TableName)
		defer func() { syncErr = checkpoints.withUnsavedState(syncErr) }()
	}

	// Add a ticker to update the progress bar every 100ms
	t := time.NewTicker(100 * time.Millisecond)
	newResources := int64(0)
	go func() {
		for {
			select {
			case <-gctx.Done():
				t.Stop()
				change := atomic.SwapInt64(&newResources, 0)
				_ = bar.Add(int(change))
				if err := bar.Finish(); err != nil {
					log.Warn().Err(err).Msg("Failed to finish progress bar")
				}
				return
			case <-t.C:
				change := atomic.SwapInt64(&newResources, 0)
				_ = bar.Add(int(change))
			}
		}
	}()

	sourceTables := map[string]bool{}

	receive := func() error {
		// Close all transformation pipelines when the source is done
		defer func() {
			for _, pipeline := range pipelineByDestinationName {
				pipeline.Close()
			}
		}()
		recv := syncClient.Recv
		if checkpoints != nil {
			recv = checkpoints.receiver(gctx, syncClient.Recv)
		}
		for {
			r, err := recv()
			if errors.Is(err, errCheckpointDue) {
				if err := checkpoints.commit(gctx); err != nil {
					return err
				}
				continue
			}
			if err != nil {
				if errors.Is(err, io.EOF) {
					break
				}
				err = fmt.Errorf("unexpected error from sync client receive: %w", err)
				if checkpoints != nil && gctx.Err() == nil {
					// a checkpoint covers only the records sent before it, so a later source error leaves it valid
					err = errors.Join(err, checkpoints.finish(gctx), checkpoints.close())
				}
				return err
			}
			syncResponseMsg := r.GetMessage()
			switch m := syncResponseMsg.(type) {
			case *plugin.Sync_Response_Insert:
				recordBytes := m.Insert.Record
				record, err := plugin.NewRecordFromBytes(recordBytes)
				if err != nil {
					return fmt.Errorf("failed to get record from bytes: %w", err)
				}

				atomic.AddInt64(&newResources, record.NumRows())
				atomic.AddInt64(&totalResources, record.NumRows())
				tableName, _ := record.Schema().Metadata().GetValue(schema.MetadataTableName)
				sourceTables[tableName] = true
				stats, _ := statsPerTable.Get(tableName)
				stats.Rows += record.NumRows()
				statsPerTable.Add(tableName, stats)
				idCollector.Observe(tableName, record)
				for i := range destinationsPbClients {
					destinationName := destinationSpecs[i].Name
					transformedRecord := destinationTransformers[i].Transform(record)
					transformedRecordBytes, err := plugin.RecordToBytes(transformedRecord)
					if err != nil {
						return fmt.Errorf("failed to transform record bytes: %w", err)
					}
					if err := pipelineByDestinationName[destinationName].Send(transformedRecordBytes); err != nil {
						if errors.Is(err, transformerpipeline.ErrPipelineClosed) {
							// If the pipeline is closed, we should stop processing records. The error that cause the pipeline to close
							// Will be returned by the pipeline itself.
							return nil
						}
						return err
					}
				}
			case *plugin.Sync_Response_DeleteRecord:
				for i := range destinationsPbClients {
					destinationName := destinationSpecs[i].Name

					// Create a minimal schema with the table name, similar to MigrateTable
					originalSchema := createTableNameSchema(m.DeleteRecord.TableName)

					// Apply the same transformation pipeline as MigrateTable
					transformedSchemaBytes, err := transformSchemaForDestination(ctx, destinationTransformers[i], transformerPbClientsByDestination[destinationName], originalSchema)
					if err != nil {
						return err
					}

					tableName, err := getTransformedTableNameFromSchema(transformedSchemaBytes)
					if err != nil {
						// Fall back to tableNameChanger if extraction fails
						log.Warn().Err(err).Str("table", m.DeleteRecord.TableName).Str("destination", destinationName).Msg("Failed to extract table name from transformed schema, falling back to tableNameChanger")
						tableName = tableNameChanger.UpdateTableName(destinationName, m.DeleteRecord.TableName)
					}

					wr := &plugin.Write_Request{}
					wr.Message = &plugin.Write_Request_DeleteRecord{
						DeleteRecord: &plugin.Write_MessageDeleteRecord{
							TableName:      tableName,
							TableRelations: m.DeleteRecord.TableRelations,
							WhereClause:    m.DeleteRecord.WhereClause,
						},
					}
					if err := writeClients[i].Send(wr); err != nil {
						return handleSendError(err, writeClients[i], "delete")
					}
				}
			case *plugin.Sync_Response_MigrateTable:
				sc, err := plugin.NewSchemaFromBytes(m.MigrateTable.Table)
				if err != nil {
					return err
				}
				table, err := schema.NewTableFromArrowSchema(sc)
				if err != nil {
					return err
				}

				sourceTables[table.Name] = true
				if table.Parent != nil {
					tableParents[table.Name] = table.Parent.Name
				}
				// This works since we sync and send migrate messages for parents before children
				if isStateBackendEnabled && (table.IsIncremental || (table.Parent != nil && skippedFromDeleteStale[table.Parent.Name])) {
					skippedFromDeleteStale[table.Name] = true
				} else {
					tablesForDeleteStale[table.Name] = true
				}
				for i := range destinationsPbClients {
					destinationName := destinationSpecs[i].Name
					transformedSchemaBytes, err := transformSchemaForDestination(ctx, destinationTransformers[i], transformerPbClientsByDestination[destinationName], sc)
					if err != nil {
						return err
					}

					// Table name might have changed due to a transformation.
					if err := tableNameChanger.LearnTableNameChange(destinationName, table.Name, transformedSchemaBytes); err != nil {
						return err
					}

					if noMigrate {
						continue
					}

					wr := &plugin.Write_Request{}
					wr.Message = &plugin.Write_Request_MigrateTable{
						MigrateTable: &plugin.Write_MessageMigrateTable{
							MigrateForce: destinationSpecs[i].MigrateMode == specs.MigrateModeForced,
							Table:        transformedSchemaBytes,
						},
					}
					if err := writeClients[i].Send(wr); err != nil {
						return handleSendError(err, writeClients[i], "migrate")
					}
				}
			case *plugin.Sync_Response_Error:
				stats, _ := statsPerTable.Get(m.Error.TableName)
				stats.Errors++
				statsPerTable.Add(m.Error.TableName, stats)
			case *plugin.Sync_Response_Checkpoint:
				if checkpoints == nil {
					return errors.New("source sent a state checkpoint, but checkpoints are not enabled for this sync")
				}
				if err := checkpoints.add(m.Checkpoint.Record); err != nil {
					return err
				}
			default:
				return fmt.Errorf("unknown message type: %T", m)
			}
			if checkpoints != nil && checkpoints.due() {
				if err := checkpoints.commit(gctx); err != nil {
					return err
				}
			}
		}
		if checkpoints != nil {
			if err := checkpoints.finish(gctx); err != nil {
				return err
			}
			return checkpoints.close()
		}
		return nil
	}
	if err := waitPreferringGroup(eg, receive); err != nil { // wait for source & transformers to finish. If any fails, sync fails.
		return err
	}

	err = syncClient.CloseSend()
	if err != nil {
		return err
	}
	totals = sourceClient.Metrics()
	sourceWarnings := totals.Warnings
	var sourceErrors uint64
	for _, val := range statsPerTable.GetAll() {
		sourceErrors += uint64(val.Errors)
	}
	if totals.Errors > sourceErrors {
		sourceErrors = totals.Errors
	}
	var metadataDataErrors error

	tableProgress := statsPerTable.GetAll()

	sourceTableNames := lo.Keys(sourceTables)
	slices.Sort(sourceTableNames)

	resourcesPerTable := lo.Reduce(sourceTableNames, func(acc map[string]uint64, tableName string, _ int) map[string]uint64 {
		acc[tableName] = uint64(tableProgress[tableName].Rows)
		return acc
	}, map[string]uint64{})

	errorsPerTable := lo.Reduce(sourceTableNames, func(acc map[string]uint64, tableName string, _ int) map[string]uint64 {
		acc[tableName] = uint64(tableProgress[tableName].Errors)
		return acc
	}, map[string]uint64{})

	durationsPerTable := map[string]uint64{}
	if syncOptions.tableDurations != nil {
		data := syncOptions.tableDurations()
		durationsPerTable = lo.Reduce(sourceTableNames, func(acc map[string]uint64, tableName string, _ int) map[string]uint64 {
			acc[tableName] = uint64(data[tableName].Milliseconds())
			return acc
		}, durationsPerTable)
	}
	syncTimeTook = time.Since(syncTime)
	sourceTablesWithRecords := map[string]bool{}
	for tableName, rows := range resourcesPerTable {
		if rows > 0 {
			sourceTablesWithRecords[tableName] = true
		}
	}
	var flushErrs []error
	for i := range destinationsClients {
		if destinationSpecs[i].WriteMode != specs.WriteModeOverwriteDeleteStale && destinationsSupportFlush && checkpoints == nil {
			if err := flushingWriteClients[i].Flush(); err != nil && !errors.As(err, new(*flushFailedError)) {
				flushErrs = append(flushErrs, fmt.Errorf("failed to flush destination %s: %w", destinationSpecs[i].Name, err))
			}
		}
		if destinationSpecs[i].WriteMode == specs.WriteModeOverwriteDeleteStale {
			// Table names might have changed due to transformers
			updatedTablesForDeleteStale := tableNameChanger.UpdateTableNames(destinationSpecs[i].Name, tablesForDeleteStale)
			if destinationsSupportFlush {
				if checkpoints == nil {
					tablesWithRecords := tableNameChanger.UpdateTableNames(destinationSpecs[i].Name, sourceTablesWithRecords)
					if err := flushingWriteClients[i].flushReportingFailedTables(tablesWithRecords); err != nil {
						flushErrs = append(flushErrs, fmt.Errorf("failed to flush destination %s: %w", destinationSpecs[i].Name, err))
						continue
					}
				}
				synced := syncedTables{names: sourceTables, parents: tableParents}.renamed(func(tableName string) string {
					return tableNameChanger.UpdateTableName(destinationSpecs[i].Name, tableName)
				})
				updatedTablesForDeleteStale = flushingWriteClients[i].withoutFailedTables(updatedTablesForDeleteStale, synced)
			}
			if err := deleteStale(writeClients[i], updatedTablesForDeleteStale, sourceName, syncTime); err != nil {
				return err
			}
		}
	}

	// why the sync stopped saving state, so that the summary tells a sync that lost records from one that crashed
	stateError := func() string {
		if checkpoints == nil {
			return ""
		}
		if err := checkpoints.failure(); err != nil {
			return (&stateNotSavedError{err: err, checkpointed: checkpoints.received}).Error()
		}
		return ""
	}
	failedTablesPerDestination := make([]uint64, len(destinationsClients))
	var failedTables uint64
	for i, destination := range flushingWriteClients {
		failedTablesPerDestination[i] = destination.failedTableCount()
		failedTables += failedTablesPerDestination[i]
	}
	summaries := make([]syncSummary, len(destinationsClients))
	for i := range destinationsClients {
		m := destinationsClients[i].Metrics()
		summary := syncSummary{
			Resources:           uint64(totalResources),
			SourceErrors:        sourceErrors,
			SourceWarnings:      sourceWarnings,
			SyncID:              uid,
			SyncTime:            syncTime,
			SourceName:          sourceSpec.Name,
			SyncDurationMs:      uint64(syncTimeTook.Milliseconds()),
			SourceVersion:       sourceSpec.Version,
			SourcePath:          sourceSpec.Path,
			SourceTables:        tableNameChanger.UpdateTableNamesSlice(destinationSpecs[i].Name, sourceTableNames),
			CLIVersion:          Version,
			DestinationErrors:   max(m.Errors, failedTablesPerDestination[i]),
			DestinationWarnings: m.Warnings,
			DestinationName:     destinationSpecs[i].Name,
			DestinationVersion:  destinationSpecs[i].Version,
			DestinationPath:     destinationSpecs[i].Path,
			ResourcesPerTable:   resourcesPerTable,
			ErrorsPerTable:      errorsPerTable,
			DurationsPerTableMs: durationsPerTable,
			StateError:          stateError(),
		}

		if destinationSpecs[i].SyncGroupId != "" {
			summary.SyncGroupID = lo.ToPtr(syncGroupId[i])
		}

		if shard != nil {
			summary.ShardNum = lo.ToPtr(int(shard.num))
			summary.ShardTotal = lo.ToPtr(int(shard.total))
		}

		summaries[i] = summary
		if !destinationSpecs[i].SyncSummary {
			continue
		}
		// Only send the summary to the destination that matches the current destination
		if err := sendSummary(writeClients[i], destinationSpecs[i], destinationTransformers[i], &summary, noMigrate); err != nil {
			metadataDataErrors = errors.Join(metadataDataErrors, err)
		}
	}

	var closeErrs []error
	if metadataDataErrors == nil {
		for i := range destinationsClients {
			if _, err := writeClients[i].CloseAndRecv(); err != nil {
				closeErrs = append(closeErrs, err)
			}
			if _, err := destinationsPbClients[i].Close(ctx, &plugin.Close_Request{}); err != nil {
				closeErrs = append(closeErrs, err)
			}
		}
	}

	// the summary files and logs come once the streams are closed, so that state_error also has failures reported as
	// they close
	finalStateError := stateError()
	for _, summary := range summaries {
		summary.StateError = finalStateError
		if err := persistSummary(summaryLocation, summary); err != nil {
			log.Warn().Err(err).Msg("Failed to persist sync summary")
		}
		log.Info().Interface("summary", summary).Msg("Sync summary")
	}
	if metadataDataErrors != nil {
		return metadataDataErrors
	}
	if err := errors.Join(append(flushErrs, closeErrs...)...); err != nil {
		return err
	}

	if checkpoints == nil {
		for _, destination := range flushingWriteClients {
			if err := destination.streamEndedAfterFailure(); err != nil {
				return err
			}
		}
	} else {
		if err := checkpoints.failure(); err != nil {
			if !checkpoints.received {
				log.Warn().Msg("The sync requested state checkpoints, but the source sent none: it has no state, or saves it itself")
			}
			for i := range destinationSpecs {
				// a source that sent no checkpoints may have saved its state itself, and then does not sync the rows again
				if checkpoints.received && destinationSpecs[i].WriteMode == specs.WriteModeAppend {
					log.Warn().Str("destination", destinationSpecs[i].Name).Msg("The next sync syncs again the records after the last saved state, so this destination, in append mode, gets them again")
				}
			}
			return &stateNotSavedError{err: err, checkpointed: checkpoints.received}
		}
	}

	atomic.StoreInt64(&isComplete, 1)

	syncErrors := sourceErrors + failedTables
	msg := "Sync completed successfully"
	if syncErrors > 0 {
		msg = "Sync completed with errors, see logs for details"
	}
	fmt.Printf("%s. Resources: %d, Errors: %d, Warnings: %d, Time: %s\n", msg, totalResources, syncErrors, totals.Warnings, syncTimeTook.Truncate(time.Second).String())
	log.Info().
		Int64("resources", totalResources).
		Uint64("errors", syncErrors).
		Uint64("warnings", totals.Warnings).
		Str("duration", syncTimeTook.Truncate(time.Second).String()).
		Str("result", msg).
		Msg("Sync summary")

	if totalResources > 0 {
		hintSelectMessage(destinationSpecs, statsPerTable, sourceTables)
	}

	return nil
}

type SyncRunTableProgressValue struct {
	Errors int64 `json:"errors"`
	Rows   int64 `json:"rows"`
}

func hintSelectMessage(destinationSpecs []specs.Destination, statsPerTable *utils.ConcurrentMap[string, SyncRunTableProgressValue], sourceTables map[string]bool) {
	val, _ := config.GetValue("first_sync_completed")
	firstSyncCompleted, _ := strconv.ParseBool(val)
	if firstSyncCompleted {
		return
	}

	if auth.NewTokenClient().GetTokenType() != auth.BearerToken {
		return
	}

	ensureDependencies := func(tableQuery tableQueries) bool {
		for _, dependency := range tableQuery.Dependencies {
			_, ok := sourceTables[dependency]
			if !ok {
				return false
			}
		}
		return true
	}

	destPaths := lo.SliceToMap(destinationSpecs, func(spec specs.Destination) (string, specs.Destination) {
		return spec.Path, spec
	})

	for _, tablePair := range tablesQueries {
		tables := lo.Keys(tablePair)
		if len(tables) == 0 {
			continue
		}
		tableName := tables[0]
		rows, ok := statsPerTable.Get(tableName)
		if !ok || rows.Rows == 0 {
			continue
		}

		tableQuery := tablePair[tableName]

		if !ensureDependencies(tableQuery) {
			continue
		}

		for _, destinationQuery := range tableQuery.Destinations {
			destinationPaths := lo.Keys(destinationQuery)
			if len(destinationPaths) == 0 {
				continue
			}
			destinationPath := destinationPaths[0]
			destSpec, ok := destPaths[destinationPath]
			if !ok {
				continue
			}

			fmt.Println()
			fmt.Println("🎉 Success!")
			fmt.Println()
			fmt.Println(tableQuery.Description)
			fmt.Println()

			args := lo.Map(destinationQuery[destinationPath].Args, func(arg string, _ int) any {
				return funk.Get(destSpec.Spec, arg, funk.WithAllowZero())
			})

			fmt.Printf(destinationQuery[destinationPath].Query+"\n", args...)

			if err := config.SetValue("first_sync_completed", "true"); err != nil {
				log.Debug().Err(err).Msg("Failed to set first_sync_completed")
			}
			return
		}
	}
}

func deleteStale(client writeClient, tables map[string]bool, sourceName string, syncTime time.Time) error {
	for tableName := range tables {
		if err := client.Send(&plugin.Write_Request{
			Message: &plugin.Write_Request_Delete{
				Delete: &plugin.Write_MessageDeleteStale{
					SourceName: sourceName,
					SyncTime:   timestamppb.New(syncTime),
					TableName:  tableName,
				},
			},
		}); err != nil {
			return err
		}
	}

	return nil
}

// createTableNameSchema creates a minimal Arrow schema containing only table metadata
// This schema can be processed through the same transformation pipeline as MigrateTable
func createTableNameSchema(tableName string) *arrow.Schema {
	md := arrow.NewMetadata([]string{schema.MetadataTableName}, []string{tableName})

	// Create a minimal schema with one dummy string field
	return arrow.NewSchema(
		[]arrow.Field{
			{Name: "_dummy", Type: arrow.BinaryTypes.String},
		},
		&md,
	)
}

// getTransformedTableNameFromSchema extracts the table name from a transformed schema
func getTransformedTableNameFromSchema(transformedSchemaBytes []byte) (string, error) {
	finalSchema, err := plugin.NewSchemaFromBytes(transformedSchemaBytes)
	if err != nil {
		return "", errors.Join(errors.New("failed to create schema from bytes"), err)
	}

	tableName, ok := finalSchema.Metadata().GetValue(schema.MetadataTableName)
	if !ok {
		return "", errors.New("table name not found in transformed schema metadata")
	}

	return tableName, nil
}

func newIDCollector(ctx context.Context, sourcePath string, destinationSpecs []specs.Destination) analytics.IDCollector {
	if platform.OnlyPlatformDestinations(destinationSpecs) {
		return analytics.NoopIDCollector{}
	}

	if !analytics.SupportedIDSource(sourcePath) {
		return analytics.NoopIDCollector{}
	}

	userID, team, environment, ok := analytics.Identity(ctx)
	if !ok {
		return analytics.NoopIDCollector{}
	}

	enabled := featureflags.BoolFlag(ctx, featureflags.AccountIDAnalytics, false, featureflags.Context{
		UserID:      userID,
		Team:        team,
		Environment: environment,
		CLIVersion:  Version,
	})
	if !enabled {
		return analytics.NoopIDCollector{}
	}

	return analytics.NewIDCollector(sourcePath, analytics.TeamAnalyticsSalt(ctx, team))
}
