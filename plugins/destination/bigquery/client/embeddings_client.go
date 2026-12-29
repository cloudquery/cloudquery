package client

import (
	"context"
	"sync"

	"github.com/cloudquery/plugin-sdk/v4/message"
)

type EmbeddingsClient interface {
	WriteTableBatch(ctx context.Context, name string, msgs message.WriteInserts) error
	WarnTablesWithoutRows()
}

func NewEmbeddingsClient(cl *Client, spec *Spec) EmbeddingsClient {
	if spec.TextEmbeddings == nil {
		return &NoOpEmbeddingsClient{}
	}
	c := &ConcreteEmbeddingsClient{
		client:    cl,
		spec:      spec.TextEmbeddings,
		ProjectID: spec.ProjectID,
		DatasetID: spec.DatasetID,
	}
	return c
}

type ConcreteEmbeddingsClient struct {
	client *Client
	spec   *TextEmbeddingsSpec

	migratedTables sync.Map
	writtenTables  sync.Map

	// The id of the project where the destination BigQuery database resides.
	ProjectID string `json:"project_id" jsonschema:"required,minLength=1"`

	//  The name of the BigQuery dataset within the project, e.g. `my_dataset`.
	//  This dataset needs to be created before running a sync or migration.
	DatasetID string `json:"dataset_id" jsonschema:"required,minLength=1"`
}

// findTableConfig returns the configuration of a source table, or nil if the table has no embeddings configured
func (c *ConcreteEmbeddingsClient) findTableConfig(name string) *TableConfig {
	for _, table := range c.spec.Tables {
		if table.SourceTableName == name {
			return &table
		}
	}
	return nil
}
