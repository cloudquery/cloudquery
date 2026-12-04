package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"cloud.google.com/go/storage"
	"github.com/cloudquery/cloudquery/plugins/destination/gcs/v5/client/spec"
	"github.com/cloudquery/filetypes/v4"
	"github.com/cloudquery/plugin-sdk/v4/writers/streamingbatchwriter"
	"google.golang.org/api/option"

	"github.com/cloudquery/plugin-sdk/v4/plugin"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

var (
	errCredentials     = errors.New("failed to create GCP storage client")
	errTestWriteFailed = errors.New("failed to write test file to GCS")
)

type Client struct {
	plugin.UnimplementedSource
	streamingbatchwriter.IgnoreMigrateTable
	streamingbatchwriter.UnimplementedDeleteStale
	streamingbatchwriter.UnimplementedDeleteRecords

	syncID string
	logger zerolog.Logger
	spec   *spec.Spec

	gcsClient *storage.Client
	bucket    *storage.BucketHandle
	*filetypes.Client

	writer *streamingbatchwriter.StreamingBatchWriter
}

func New(ctx context.Context, logger zerolog.Logger, s []byte, newClientOpts plugin.NewClientOptions) (plugin.Client, error) {
	c := &Client{
		logger: logger.With().Str("module", "gcs").Logger(),
		syncID: newClientOpts.InvocationID,
	}
	if newClientOpts.NoConnection && isEmptySpec(s) {
		return c, nil
	}

	c.spec = &spec.Spec{}
	if err := json.Unmarshal(s, c.spec); err != nil {
		return nil, fmt.Errorf("failed to unmarshal gcs spec: %w", err)
	}
	if err := c.spec.Validate(); err != nil {
		return nil, err
	}
	c.spec.SetDefaults()

	filetypesClient, err := filetypes.NewClient(&c.spec.FileSpec)
	if err != nil {
		return nil, fmt.Errorf("failed to create filetypes client: %w", err)
	}
	c.Client = filetypesClient

	if newClientOpts.NoConnection {
		return c, nil
	}

	opts := []option.ClientOption{}
	if len(c.spec.ServiceAccountKeyJSON) != 0 {
		opts = append(opts, option.WithAuthCredentialsJSON(option.ServiceAccount, []byte(c.spec.ServiceAccountKeyJSON)))
	}
	c.gcsClient, err = storage.NewClient(ctx, opts...)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errCredentials, err)
	}
	c.bucket = c.gcsClient.Bucket(c.spec.Bucket)
	if err := c.probeBucketAccess(ctx); err != nil {
		_ = c.gcsClient.Close()
		c.gcsClient = nil
		return nil, err
	}

	c.writer, err = streamingbatchwriter.New(c,
		streamingbatchwriter.WithBatchSizeRows(*c.spec.BatchSize),
		streamingbatchwriter.WithBatchSizeBytes(*c.spec.BatchSizeBytes),
		streamingbatchwriter.WithBatchTimeout(c.spec.BatchTimeout.Duration()),
		streamingbatchwriter.WithLogger(c.logger),
	)
	if err != nil {
		return nil, err
	}

	return c, nil
}

func (c *Client) probeBucketAccess(ctx context.Context) error {
	object := c.bucket.Object("/tmp/.cq-test-file-" + uuid.NewString())
	gcpWriter := object.NewWriter(ctx)
	if _, err := gcpWriter.Write([]byte("")); err != nil {
		return fmt.Errorf("%w: %w", errTestWriteFailed, err)
	}
	if err := gcpWriter.Close(); err != nil {
		return fmt.Errorf("%w: %w", errTestWriteFailed, err)
	}
	_ = object.Delete(ctx)

	return nil
}

func isEmptySpec(s []byte) bool {
	trimmed := bytes.TrimSpace(s)
	return len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null"))
}

func (c *Client) Close(ctx context.Context) error {
	var err error
	if c.writer != nil {
		err = c.writer.Close(ctx)
	}
	if c.gcsClient != nil {
		err = errors.Join(err, c.gcsClient.Close())
	}
	return err
}
