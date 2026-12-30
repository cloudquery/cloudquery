package client

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"text/template"

	"cloud.google.com/go/bigquery"
	"github.com/cloudquery/plugin-sdk/v4/message"
)

const (
	CQIDColumn         = "_cq_id"
	cqIDsParameterName = "cq_ids"
)

func (c *ConcreteEmbeddingsClient) WriteTableBatch(ctx context.Context, name string, msgs message.WriteInserts) error {
	c.writtenTables.Store(name, struct{}{})

	tableConfig := c.findTableConfig(name)
	if tableConfig == nil {
		return nil
	}

	if _, ok := c.migratedTables.Load(name); !ok {
		if err := c.migrateTable(ctx, tableConfig); err != nil {
			return fmt.Errorf("failed to migrate embeddings table %s: %w", tableConfig.TargetTableName, err)
		}
		c.migratedTables.Store(name, struct{}{})
	}

	cqIDs, err := extractCqIDs(msgs)
	if err != nil {
		return fmt.Errorf("failed to extract CQ IDs: %w", err)
	}

	sql, parameters, err := c.buildEmbeddingQuery(tableConfig, cqIDs)
	if err != nil {
		return fmt.Errorf("failed to build embedding query: %w", err)
	}

	query := c.client.client.Query(sql)
	query.Parameters = parameters
	job, err := query.Run(ctx)
	if err != nil {
		return fmt.Errorf("failed to execute embedding query: %w", err)
	}

	status, err := job.Wait(ctx)
	if err != nil {
		return fmt.Errorf("failed to wait for embedding query: %w", err)
	}

	if status.Err() != nil {
		return fmt.Errorf("embedding query failed: %w", status.Err())
	}

	return nil
}

func (c *ConcreteEmbeddingsClient) WarnTablesWithoutRows() {
	wroteRows := false
	c.writtenTables.Range(func(_, _ any) bool {
		wroteRows = true
		return false
	})
	// a migration also closes the client, without writing rows to any table
	if !wroteRows {
		return
	}

	var tables []string
	for _, table := range c.spec.Tables {
		if _, ok := c.writtenTables.Load(table.SourceTableName); !ok {
			tables = append(tables, table.SourceTableName)
		}
	}
	if len(tables) == 0 {
		return
	}
	c.client.logger.Warn().Int("num_tables", len(tables)).Strs("tables", tables).Msg("This sync wrote no rows to some tables, so it generated no embeddings for them. If no other source or shard writes to them, check their names in text_embeddings.tables")
}

func (c *ConcreteEmbeddingsClient) validateQueryIdentifiers(tableConfig *TableConfig) error {
	if err := tableConfig.validateIdentifiers(); err != nil {
		return err
	}
	if err := validateQuotedIdentifier("project_id", c.ProjectID); err != nil {
		return err
	}
	if err := validateQuotedIdentifier("dataset_id", c.DatasetID); err != nil {
		return err
	}
	return validateQuotedIdentifier("remote_model_name", c.spec.RemoteModelName)
}

func (c *ConcreteEmbeddingsClient) buildEmbeddingQuery(tableConfig *TableConfig, cqIDs []string) (string, []bigquery.QueryParameter, error) {
	if err := c.validateQueryIdentifiers(tableConfig); err != nil {
		return "", nil, err
	}

	// Build embed columns concatenated with newlines
	embedColumnsExpr := strings.Join(tableConfig.EmbedColumns, " || '\\n' || ")

	// Build metadata columns for SELECT
	metadataColumns := make([]string, len(tableConfig.MetadataColumns))
	copy(metadataColumns, tableConfig.MetadataColumns)
	metadataColumnsStr := strings.Join(metadataColumns, ", ")

	// Build the query template
	queryTemplate := `
INSERT INTO ` + "`{{.ProjectID}}.{{.DatasetID}}.{{.TargetTableName}}`" + ` ({{.MetadataColumns}}, chunk_id, chunk_text, embedding)
WITH docs AS (
  SELECT 
    {{.MetadataColumns}},
    {{.EmbedColumnsExpr}} AS content
  FROM ` + "`{{.ProjectID}}.{{.DatasetID}}.{{.SourceTableName}}`" + `
  WHERE _cq_id IN UNNEST(@{{.CqIDsParameter}})
),
params AS (
  SELECT 
    {{.ChunkSize}} AS chunk_size,
    {{.ChunkOverlap}} AS overlap
),
offsets AS (
  SELECT 
    {{.MetadataColumns}},
    GENERATE_ARRAY(0, LENGTH(d.content) - 1, p.chunk_size - p.overlap) AS starts,
    d.content,
    p.chunk_size
  FROM docs d, params p
),
chunks AS (
  SELECT
    {{.MetadataColumns}},
    i AS chunk_id,
    SUBSTR(content, start + 1, chunk_size) AS chunk_text
  FROM offsets, UNNEST(starts) AS start WITH OFFSET i
),
embeddings AS (
  SELECT
    {{.MetadataColumns}},
    chunk_id,
    chunk_text,
    ml_generate_embedding_result AS embedding
  FROM ML.GENERATE_EMBEDDING(
    MODEL ` + "`{{.ProjectID}}.{{.DatasetID}}.{{.RemoteModelName}}`" + `,
    (
      SELECT 
        {{.MetadataColumns}},
        chunk_id,
        chunk_text,
        chunk_text AS content
      FROM chunks
    )
  )
)
SELECT
  {{.MetadataColumns}},
  chunk_id,
  chunk_text,
  embedding
FROM embeddings`

	// Prepare template data
	tmplData := struct {
		ProjectID        string
		DatasetID        string
		SourceTableName  string
		TargetTableName  string
		MetadataColumns  string
		EmbedColumnsExpr string
		CqIDsParameter   string
		ChunkSize        int
		ChunkOverlap     int
		RemoteModelName  string
	}{
		ProjectID:        c.ProjectID,
		DatasetID:        c.DatasetID,
		SourceTableName:  tableConfig.SourceTableName,
		TargetTableName:  tableConfig.TargetTableName,
		MetadataColumns:  metadataColumnsStr,
		EmbedColumnsExpr: embedColumnsExpr,
		CqIDsParameter:   cqIDsParameterName,
		ChunkSize:        c.spec.TextSplitter.RecursiveText.ChunkSize,
		ChunkOverlap:     c.spec.TextSplitter.RecursiveText.ChunkOverlap,
		RemoteModelName:  c.spec.RemoteModelName,
	}

	// Execute template
	tmpl, err := template.New("embedding_query").Parse(queryTemplate)
	if err != nil {
		return "", nil, fmt.Errorf("failed to parse query template: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, tmplData); err != nil {
		return "", nil, fmt.Errorf("failed to execute query template: %w", err)
	}

	return buf.String(), []bigquery.QueryParameter{{Name: cqIDsParameterName, Value: cqIDs}}, nil
}
