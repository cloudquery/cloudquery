package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/cloudquery/plugin-sdk/v4/plugin"
	"github.com/cloudquery/plugin-sdk/v4/writers/batchwriter"
	"github.com/neo4j/neo4j-go-driver/v6/neo4j"
	"github.com/neo4j/neo4j-go-driver/v6/neo4j/config"
	"github.com/rs/zerolog"
)

type Client struct {
	plugin.UnimplementedSource
	batchwriter.UnimplementedDeleteRecord
	logger zerolog.Logger
	spec   *Spec
	client neo4j.Driver
	writer *batchwriter.BatchWriter
}

func New(ctx context.Context, logger zerolog.Logger, spec []byte, opts plugin.NewClientOptions) (plugin.Client, error) {
	c := &Client{
		logger: logger.With().Str("module", "neo4j").Logger(),
	}
	if opts.NoConnection {
		return c, nil
	}
	c.spec = &Spec{}
	if err := json.Unmarshal(spec, c.spec); err != nil {
		return nil, fmt.Errorf("failed to unmarshal spec: %w, %w", errInvalidSpec, err)
	}
	if err := c.spec.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w", errInvalidSpec, err)
	}
	c.spec.SetDefaults()

	var err error
	c.client, err = neo4j.NewDriver(c.spec.ConnectionString, neo4j.BasicAuth(c.spec.Username, c.spec.Password, ""), func(c *config.Config) {
		c.Log = &Logger{Base: logger}
	})
	if err != nil {
		return nil, err
	}

	if err := c.client.VerifyConnectivity(ctx); err != nil {
		if neo4j.IsConnectivityError(err) {
			return nil, fmt.Errorf("%w: %w", errUnreachable, err)
		}
		return nil, fmt.Errorf("%w: %w", errUnauthorized, err)
	}

	c.writer, err = batchwriter.New(c, batchwriter.WithBatchSize(c.spec.BatchSize), batchwriter.WithBatchSizeBytes(c.spec.BatchSizeBytes), batchwriter.WithLogger(c.logger))
	if err != nil {
		return nil, err
	}

	return c, nil
}

func (c *Client) Close(ctx context.Context) error {
	if c.client == nil {
		return errors.New("client already closed or not initialized")
	}
	if err := c.writer.Close(ctx); err != nil {
		_ = c.client.Close(ctx)
		return fmt.Errorf("failed to close writer: %w", err)
	}
	return c.client.Close(ctx)
}

func (c *Client) Session(ctx context.Context, cf neo4j.SessionConfig) neo4j.Session {
	if c.logger.GetLevel() <= zerolog.DebugLevel {
		cf.BoltLogger = &Logger{Base: c.logger}
	}

	// maintain consistency across sessions as well
	cf.BookmarkManager = c.client.ExecuteQueryBookmarkManager()

	return c.client.NewSession(ctx, cf)
}
