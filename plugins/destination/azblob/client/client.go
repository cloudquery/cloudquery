package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob"
	"github.com/cloudquery/cloudquery/plugins/destination/azblob/v4/client/spec"
	"github.com/cloudquery/filetypes/v4"
	"github.com/cloudquery/plugin-sdk/v4/plugin"
	"github.com/cloudquery/plugin-sdk/v4/writers/streamingbatchwriter"
	"github.com/rs/zerolog"
)

const storageScope = "https://storage.azure.com/.default"

var newCredential = func(azureCloud spec.Cloud) (azcore.TokenCredential, error) {
	return azidentity.NewDefaultAzureCredential(credentialOptions(azureCloud))
}

func credentialOptions(azureCloud spec.Cloud) *azidentity.DefaultAzureCredentialOptions {
	return &azidentity.DefaultAzureCredentialOptions{
		ClientOptions: azcore.ClientOptions{Cloud: azureCloud.Configuration()},
	}
}

var newStorageClient = azblob.NewClient

var (
	errCredentialFailed    = errors.New("failed to authenticate with Azure")
	errStorageClientFailed = errors.New("failed to create Azure storage client")
	errTestWriteFailed     = errors.New("failed to write test file to Azure")
)

type Client struct {
	plugin.UnimplementedSource
	streamingbatchwriter.IgnoreMigrateTable
	streamingbatchwriter.UnimplementedDeleteStale
	streamingbatchwriter.UnimplementedDeleteRecords

	logger zerolog.Logger
	spec   *spec.Spec
	*filetypes.Client
	writer *streamingbatchwriter.StreamingBatchWriter

	storageClient *azblob.Client
}

func New(ctx context.Context, logger zerolog.Logger, s []byte, opts plugin.NewClientOptions) (plugin.Client, error) {
	c := &Client{
		logger: logger.With().Str("module", "azb").Logger(),
	}
	if opts.NoConnection && isEmptySpec(s) {
		return c, nil
	}

	c.spec = &spec.Spec{}
	if err := json.Unmarshal(s, c.spec); err != nil {
		return nil, fmt.Errorf("failed to unmarshal azblob spec: %w", err)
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

	if opts.NoConnection {
		return c, nil
	}

	cred, err := newCredential(c.spec.Cloud)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errCredentialFailed, err)
	}
	if _, err := cred.GetToken(ctx, policy.TokenRequestOptions{Scopes: []string{storageScope}}); err != nil {
		return nil, fmt.Errorf("%w: %w", errCredentialFailed, err)
	}
	c.storageClient, err = newStorageClient(c.spec.ServiceURL(), cred, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errStorageClientFailed, err)
	}

	_, err = c.storageClient.UploadStream(ctx, c.spec.Container, "cq-test-file", strings.NewReader(""), nil)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errTestWriteFailed, err)
	}

	c.writer, err = streamingbatchwriter.New(c,
		streamingbatchwriter.WithLogger(c.logger),
		streamingbatchwriter.WithBatchSizeRows(*c.spec.BatchSize),
		streamingbatchwriter.WithBatchSizeBytes(*c.spec.BatchSizeBytes),
		streamingbatchwriter.WithBatchTimeout(c.spec.BatchTimeout.Duration()),
	)
	if err != nil {
		return nil, err
	}

	return c, nil
}

func isEmptySpec(s []byte) bool {
	trimmed := bytes.TrimSpace(s)
	return len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null"))
}

func (c *Client) Close(ctx context.Context) error {
	if c.writer == nil {
		return nil
	}
	return c.writer.Close(ctx)
}
