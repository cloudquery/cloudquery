package client

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path"
	"strings"
	"sync"
	"testing"
	"time"

	"cloud.google.com/go/bigquery"
	"github.com/apache/arrow-go/v18/arrow"
	"github.com/apache/arrow-go/v18/arrow/array"
	"github.com/apache/arrow-go/v18/arrow/memory"
	"github.com/cloudquery/plugin-sdk/v4/message"
	"github.com/cloudquery/plugin-sdk/v4/writers/batchwriter"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"
	"golang.org/x/sync/errgroup"
	"google.golang.org/api/option"
)

func newTestEmbeddingsClient() *ConcreteEmbeddingsClient {
	spec := &TextEmbeddingsSpec{RemoteModelName: "embedding_model"}
	spec.SetDefaults()
	return &ConcreteEmbeddingsClient{
		spec:      spec,
		ProjectID: "my-project",
		DatasetID: "my_dataset",
	}
}

func newTestTableConfig() *TableConfig {
	return &TableConfig{
		SourceTableName: "source_table",
		TargetTableName: "target_table",
		EmbedColumns:    []string{"title", "body"},
		MetadataColumns: []string{"_cq_id", "name"},
	}
}

func TestBuildEmbeddingQueryBindsCqIDsAsParameter(t *testing.T) {
	cqIDs := []string{
		"7b0e6b0c-1f5c-4c53-9d5e-0a8f4f6f1c11",
		"x'); DROP TABLE `my-project.my_dataset.source_table`; --",
	}

	sql, parameters, err := newTestEmbeddingsClient().buildEmbeddingQuery(newTestTableConfig(), cqIDs)
	require.NoError(t, err)

	for _, cqID := range cqIDs {
		require.NotContains(t, sql, cqID)
	}
	require.NotContains(t, sql, "DROP TABLE")
	require.Contains(t, sql, "WHERE _cq_id IN UNNEST(@cq_ids)")
	require.Equal(t, []bigquery.QueryParameter{{Name: "cq_ids", Value: cqIDs}}, parameters)
}

func TestBuildEmbeddingQueryKeepsIdentifiers(t *testing.T) {
	sql, _, err := newTestEmbeddingsClient().buildEmbeddingQuery(newTestTableConfig(), []string{"id"})
	require.NoError(t, err)

	require.Contains(t, sql, "INSERT INTO `my-project.my_dataset.target_table` (_cq_id, name, chunk_id, chunk_text, embedding)")
	require.Contains(t, sql, "FROM `my-project.my_dataset.source_table`")
	require.Contains(t, sql, "MODEL `my-project.my_dataset.embedding_model`")
	require.Contains(t, sql, `title || '\n' || body AS content`)
	require.Contains(t, sql, "1000 AS chunk_size")
	require.Contains(t, sql, "100 AS overlap")
}

func TestBuildEmbeddingQueryRejectsUnsafeIdentifiers(t *testing.T) {
	const injection = "x` WHERE FALSE; DROP TABLE t; --"
	cases := map[string]func(c *ConcreteEmbeddingsClient, tableConfig *TableConfig){
		"source table":    func(_ *ConcreteEmbeddingsClient, tc *TableConfig) { tc.SourceTableName = injection },
		"target table":    func(_ *ConcreteEmbeddingsClient, tc *TableConfig) { tc.TargetTableName = injection },
		"embed column":    func(_ *ConcreteEmbeddingsClient, tc *TableConfig) { tc.EmbedColumns = []string{"title", "(SELECT 1)"} },
		"metadata column": func(_ *ConcreteEmbeddingsClient, tc *TableConfig) { tc.MetadataColumns = []string{"_cq_id, 1"} },
		"project":         func(c *ConcreteEmbeddingsClient, _ *TableConfig) { c.ProjectID = injection },
		"dataset":         func(c *ConcreteEmbeddingsClient, _ *TableConfig) { c.DatasetID = injection },
		"remote model":    func(c *ConcreteEmbeddingsClient, _ *TableConfig) { c.spec.RemoteModelName = injection },
	}
	for description, mutate := range cases {
		t.Run(description, func(t *testing.T) {
			c := newTestEmbeddingsClient()
			tableConfig := newTestTableConfig()
			mutate(c, tableConfig)

			sql, parameters, err := c.buildEmbeddingQuery(tableConfig, []string{"id"})
			require.ErrorContains(t, err, "invalid")
			require.Empty(t, sql)
			require.Nil(t, parameters)
		})
	}
}

type fakeBigQuery struct {
	mu             sync.Mutex
	tables         map[string]bool
	hiddenOnce     map[string]bool
	creates        map[string]int
	partitionedBy  map[string]string
	embeddingsJobs int
}

func (f *fakeBigQuery) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	const job = `{"jobReference":{"projectId":"project","jobId":"job"},"configuration":{"query":{}},"status":{"state":"DONE"}}`
	w.Header().Set("Content-Type", "application/json")
	reply := func(code int, body string) {
		w.WriteHeader(code)
		_, _ = w.Write([]byte(body))
	}

	switch {
	case strings.HasSuffix(r.URL.Path, "/insertAll"):
		reply(http.StatusOK, `{}`)
	case r.Method == http.MethodGet && strings.Contains(r.URL.Path, "/tables/"):
		name := path.Base(r.URL.Path)
		f.mu.Lock()
		exists := f.tables[name] && !f.hiddenOnce[name]
		delete(f.hiddenOnce, name)
		f.mu.Unlock()
		if !exists {
			// hold the answer so that concurrent writers all see the table as missing
			time.Sleep(50 * time.Millisecond)
			reply(http.StatusNotFound, `{"error":{"code":404}}`)
			return
		}
		reply(http.StatusOK, `{"schema":{"fields":[{"name":"_cq_id","type":"STRING"},{"name":"_cq_sync_time","type":"TIMESTAMP"},{"name":"title","type":"STRING"}]}}`)
	case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/tables"):
		var table struct {
			TableReference struct {
				TableID string `json:"tableId"`
			} `json:"tableReference"`
			Schema struct {
				Fields []struct {
					Name string `json:"name"`
				} `json:"fields"`
			} `json:"schema"`
			TimePartitioning struct {
				Field string `json:"field"`
			} `json:"timePartitioning"`
		}
		if err := json.NewDecoder(r.Body).Decode(&table); err != nil {
			reply(http.StatusBadRequest, `{"error":{"code":400}}`)
			return
		}
		partitionField := table.TimePartitioning.Field
		hasPartitionField := partitionField == ""
		for _, field := range table.Schema.Fields {
			hasPartitionField = hasPartitionField || field.Name == partitionField
		}
		if !hasPartitionField {
			reply(http.StatusBadRequest, `{"error":{"code":400,"message":"The field specified for partitioning cannot be found in the schema"}}`)
			return
		}
		name := table.TableReference.TableID
		f.mu.Lock()
		f.partitionedBy[name] = partitionField
		f.creates[name]++
		exists := f.tables[name]
		f.tables[name] = true
		f.mu.Unlock()
		if exists {
			reply(http.StatusConflict, `{"error":{"code":409,"message":"Already Exists"}}`)
			return
		}
		reply(http.StatusOK, `{}`)
	case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/jobs"):
		f.mu.Lock()
		f.embeddingsJobs++
		f.mu.Unlock()
		reply(http.StatusOK, job)
	case strings.Contains(r.URL.Path, "/queries/"):
		reply(http.StatusOK, `{"jobComplete":true}`)
	case strings.Contains(r.URL.Path, "/jobs/"):
		reply(http.StatusOK, job)
	default:
		reply(http.StatusNotImplemented, `{"error":{"code":501}}`)
	}
}

func newFakeBigQueryClient(t *testing.T, existingTables ...string) (*Client, *fakeBigQuery) {
	fake := &fakeBigQuery{tables: map[string]bool{}, hiddenOnce: map[string]bool{}, creates: map[string]int{}, partitionedBy: map[string]string{}}
	for _, name := range existingTables {
		fake.tables[name] = true
	}
	srv := httptest.NewServer(fake)
	t.Cleanup(srv.Close)

	bq, err := bigquery.NewClient(t.Context(), "project", option.WithEndpoint(srv.URL), option.WithoutAuthentication())
	require.NoError(t, err)
	t.Cleanup(func() { _ = bq.Close() })

	c := &Client{
		logger: zerolog.Nop(),
		client: bq,
		spec: Spec{
			ProjectID: "project",
			DatasetID: "dataset",
			TextEmbeddings: &TextEmbeddingsSpec{
				RemoteModelName: "embedding_model",
				Tables: []TableConfig{
					{SourceTableName: "source_a", TargetTableName: "target_a", EmbedColumns: []string{"title"}},
					{SourceTableName: "source_b", TargetTableName: "target_b", EmbedColumns: []string{"title"}},
				},
			},
		},
	}
	c.spec.SetDefaults()
	c.embeddingsClient = NewEmbeddingsClient(c, &c.spec)
	return c, fake
}

func newTestInserts(t *testing.T) message.WriteInserts {
	builder := array.NewRecordBuilder(memory.DefaultAllocator, arrow.NewSchema([]arrow.Field{{Name: CQIDColumn, Type: arrow.BinaryTypes.String}}, nil))
	defer builder.Release()
	builder.Field(0).(*array.StringBuilder).Append("id")
	record := builder.NewRecordBatch()
	t.Cleanup(record.Release)
	return message.WriteInserts{{Record: record}}
}

func TestWriteTableBatchSkipsEmbeddingsForUnconfiguredTable(t *testing.T) {
	c, fake := newFakeBigQueryClient(t)

	require.NoError(t, c.WriteTableBatch(t.Context(), "unconfigured", newTestInserts(t)))

	require.Empty(t, fake.creates)
	require.Zero(t, fake.embeddingsJobs)
}

func TestWriteTableBatchCreatesEachEmbeddingsTableOnce(t *testing.T) {
	c, fake := newFakeBigQueryClient(t, "source_a", "source_b")
	inserts := newTestInserts(t)

	var eg errgroup.Group
	for _, name := range []string{"source_a", "source_b"} {
		eg.Go(func() error { return c.WriteTableBatch(t.Context(), name, inserts) })
	}
	require.NoError(t, eg.Wait())
	require.NoError(t, c.WriteTableBatch(t.Context(), "source_a", inserts))

	require.Equal(t, map[string]int{"target_a": 1, "target_b": 1}, fake.creates)
	require.Equal(t, 3, fake.embeddingsJobs)
}

func TestWriteTableBatchIgnoresOtherMissingSourceTables(t *testing.T) {
	c, fake := newFakeBigQueryClient(t, "source_a")

	require.NoError(t, c.WriteTableBatch(t.Context(), "source_a", newTestInserts(t)))

	require.Equal(t, map[string]int{"target_a": 1}, fake.creates)
	require.Equal(t, 1, fake.embeddingsJobs)
}

func TestWriteTableBatchAcceptsEmbeddingsTableCreatedByAnotherSync(t *testing.T) {
	c, fake := newFakeBigQueryClient(t, "source_a", "target_a")
	fake.hiddenOnce["target_a"] = true

	require.NoError(t, c.WriteTableBatch(t.Context(), "source_a", newTestInserts(t)))

	require.Equal(t, map[string]int{"target_a": 1}, fake.creates)
	require.Equal(t, 1, fake.embeddingsJobs)
}

func TestWriteTableBatchRetriesFailedEmbeddingsMigration(t *testing.T) {
	c, fake := newFakeBigQueryClient(t, "source_a")
	fake.hiddenOnce["source_a"] = true
	inserts := newTestInserts(t)

	require.ErrorContains(t, c.WriteTableBatch(t.Context(), "source_a", inserts), "failed to migrate embeddings table target_a")
	require.NoError(t, c.WriteTableBatch(t.Context(), "source_a", inserts))

	require.Equal(t, map[string]int{"target_a": 1}, fake.creates)
	require.Equal(t, 1, fake.embeddingsJobs)
}

func TestWriteTableBatchPartitionsEmbeddingsTableOnlyBySyncTimeColumn(t *testing.T) {
	cases := map[string]struct {
		metadataColumns []string
		partitionedBy   string
		warning         string
	}{
		"without sync time column": {metadataColumns: []string{"_cq_id"}, warning: "without time_partitioning"},
		"with sync time column":    {metadataColumns: []string{"_cq_id", "_cq_sync_time"}, partitionedBy: "_cq_sync_time"},
	}
	for description, tc := range cases {
		t.Run(description, func(t *testing.T) {
			c, fake := newFakeBigQueryClient(t, "source_a")
			var logs bytes.Buffer
			c.logger = zerolog.New(&logs).Level(zerolog.WarnLevel)
			c.spec.TimePartitioning = TimePartitioningOptionDay
			c.spec.TextEmbeddings.Tables[0].MetadataColumns = tc.metadataColumns

			require.NoError(t, c.WriteTableBatch(t.Context(), "source_a", newTestInserts(t)))

			require.Equal(t, map[string]string{"target_a": tc.partitionedBy}, fake.partitionedBy)
			require.Equal(t, 1, fake.embeddingsJobs)
			if tc.warning == "" {
				require.Empty(t, logs.String())
			} else {
				require.Contains(t, logs.String(), tc.warning)
			}
		})
	}
}

func TestCloseWarnsAboutConfiguredTablesWithoutRows(t *testing.T) {
	cases := map[string]struct {
		written []string
		warned  []string
	}{
		"one configured table without rows": {written: []string{"source_a"}, warned: []string{"source_b"}},
		"only unconfigured tables written":  {written: []string{"unconfigured"}, warned: []string{"source_a", "source_b"}},
		"all configured tables written":     {written: []string{"source_a", "source_b"}},
		"migration without rows":            {},
	}
	for description, tc := range cases {
		t.Run(description, func(t *testing.T) {
			c, _ := newFakeBigQueryClient(t, "source_a", "source_b")
			var logs bytes.Buffer
			c.logger = zerolog.New(&logs).Level(zerolog.WarnLevel)
			var err error
			c.writer, err = batchwriter.New(c)
			require.NoError(t, err)
			for _, name := range tc.written {
				require.NoError(t, c.WriteTableBatch(t.Context(), name, newTestInserts(t)))
			}

			require.NoError(t, c.Close(t.Context()))

			if len(tc.warned) == 0 {
				require.Empty(t, logs.String())
				return
			}
			var entry struct {
				Level     string   `json:"level"`
				NumTables int      `json:"num_tables"`
				Tables    []string `json:"tables"`
			}
			require.NoError(t, json.Unmarshal(logs.Bytes(), &entry), "expected a single log line")
			require.Equal(t, zerolog.LevelWarnValue, entry.Level)
			require.Equal(t, len(tc.warned), entry.NumTables)
			require.Equal(t, tc.warned, entry.Tables)
		})
	}
}
