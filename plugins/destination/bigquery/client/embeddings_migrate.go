package client

import (
	"context"
	"fmt"

	"cloud.google.com/go/bigquery"
	pluginSchema "github.com/cloudquery/plugin-sdk/v4/schema"
)

func (c *ConcreteEmbeddingsClient) migrateTable(ctx context.Context, tableConfig *TableConfig) error {
	schema, err := c.buildSchemaForEmbeddingsTable(ctx, tableConfig)
	if err != nil {
		return err
	}

	if ok, err := c.client.doesTableExist(ctx, c.client.client, tableConfig.TargetTableName); err != nil {
		return err
	} else if ok {
		return nil
	}

	tm := bigquery.TableMetadata{
		Name:             tableConfig.TargetTableName,
		Location:         "",
		Description:      fmt.Sprintf("Embeddings for table %s", tableConfig.SourceTableName),
		Schema:           schema,
		TimePartitioning: c.client.timePartitioning(),
	}

	// another sync, such as a second shard, can create the table after the check above
	if err := c.client.client.DatasetInProject(c.ProjectID, c.DatasetID).Table(tableConfig.TargetTableName).Create(ctx, &tm); err != nil && !isAPIConflictError(err) {
		return err
	}
	return c.client.waitForTableToExist(ctx, c.client.client, &pluginSchema.Table{Name: tableConfig.TargetTableName})
}

func (c *ConcreteEmbeddingsClient) buildSchemaForEmbeddingsTable(ctx context.Context, tableConfig *TableConfig) ([]*bigquery.FieldSchema, error) {
	md, err := c.client.client.DatasetInProject(c.ProjectID, c.DatasetID).Table(tableConfig.SourceTableName).Metadata(ctx)
	if err != nil {
		return nil, err
	}

	metadataColumnSet := sliceToSet(tableConfig.MetadataColumns)
	columns := baseColumns()
	for _, column := range md.Schema {
		if _, ok := metadataColumnSet[column.Name]; ok {
			columns = append(columns, column)
		}
	}

	return columns, nil
}

func baseColumns() []*bigquery.FieldSchema {
	return []*bigquery.FieldSchema{
		{Name: "chunk_id", Type: bigquery.IntegerFieldType, Required: true},
		{Name: "chunk_text", Type: bigquery.StringFieldType, Required: true},
		{Name: "embedding", Type: bigquery.FloatFieldType, Repeated: true, Required: true},
	}
}
