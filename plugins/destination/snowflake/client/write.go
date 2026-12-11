package client

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/apache/arrow-go/v18/arrow/array"
	"github.com/cloudquery/plugin-sdk/v4/message"
	"github.com/cloudquery/plugin-sdk/v4/schema"
	"github.com/goccy/go-json"
)

const (
	createFileFormatIfNotExists = `create file format if not exists cq_plugin_json_format type = 'JSON'`
	createStageIfNotExists      = `create stage if not exists cq_plugin_stage file_format = cq_plugin_json_format;`
	putFileIntoStage            = `put 'file://%v' @cq_plugin_stage auto_compress=true`
	copyIntoTable               = `copy into %s from '@cq_plugin_stage' files=('%s.gz') on_error = ABORT_STATEMENT file_format = (format_name = cq_plugin_json_format) match_by_column_name = case_insensitive`
	// MERGE fails with error 100090 when two source rows match one target row, so keep only the last row
	// for each primary key in the batch.
	mergeIntoTable = `MERGE INTO %s AS dest USING (SELECT %s FROM @cq_plugin_stage/%s.gz t QUALIFY ROW_NUMBER() OVER (PARTITION BY %s ORDER BY METADATA$FILE_ROW_NUMBER DESC) = 1) AS source ON %s WHEN MATCHED THEN %s WHEN NOT MATCHED THEN %s`
)

var (
	unsafeFileNameChars  = regexp.MustCompile(`[^A-Za-z0-9_]`)
	stringLiteralEscaper = strings.NewReplacer(`\`, `\\`, `'`, `\'`)
)

func (c *Client) Write(ctx context.Context, msgs <-chan message.WriteMessage) error {
	if err := c.writer.Write(ctx, msgs); err != nil {
		return err
	}
	if err := c.writer.Flush(ctx); err != nil {
		return fmt.Errorf("failed to flush writer: %w", err)
	}
	return nil
}

func (c *Client) WriteTableBatch(ctx context.Context, name string, msgs message.WriteInserts) error {
	// if there are no messages, we can skip the write. Ideally this should be handled in the BatchWriter, but this is a good safeguard until the fix can be implemented
	// upstream
	if len(msgs) == 0 {
		return nil
	}

	if err := c.setupWrite(ctx); err != nil {
		return err
	}

	f, err := os.CreateTemp(os.TempDir(), stageFilePattern(name))
	if err != nil {
		return err
	}
	if c.spec.LeaveStageFiles {
		c.logger.Info().Str("filename", f.Name()).Str("table", name).Msg("Created stage file")
	}
	defer func() {
		f.Close()
		if !c.spec.LeaveStageFiles {
			os.Remove(f.Name())
		}
	}()

	enc := json.NewEncoder(f)
	enc.SetEscapeHTML(false)

	for _, r := range msgs {
		arr := array.RecordToStructArray(r.Record)
		for i := 0; i < arr.Len(); i++ {
			if err := enc.Encode(arr.GetOneForMarshal(i)); err != nil {
				return err
			}
		}
	}

	if err := f.Close(); err != nil {
		return fmt.Errorf("failed to close temp file with last resource %s: %w", f.Name(), err)
	}

	sql := fmt.Sprintf(putFileIntoStage, escapePath(f.Name()))

	if _, err := c.db.ExecContext(ctx, sql); err != nil {
		return fmt.Errorf("failed to put file into stage with last resource %s: %w", sql, err)
	}

	table := msgs[0].GetTable()

	// if the table has primary keys, use MERGE in order to upsert rather than just append
	if len(table.PrimaryKeys()) > 0 {
		return c.mergeIntoTable(ctx, table, f)
	}

	return c.copyIntoTable(ctx, table, f)
}

func (c *Client) copyIntoTable(ctx context.Context, table *schema.Table, f *os.File) error {
	sql := fmt.Sprintf(copyIntoTable, sanitizeTable(table.Name), escapePath(filepath.Base(f.Name())))

	if _, err := c.db.ExecContext(ctx, sql); err != nil {
		return fmt.Errorf("failed to copy file into table with last resource %s: %w", sql, err)
	}

	return nil
}

func (c *Client) mergeIntoTable(ctx context.Context, table *schema.Table, f *os.File) error {
	// https://docs.snowflake.com/en/sql-reference/sql/merge#syntax
	sql := fmt.Sprintf(mergeIntoTable, sanitizeTable(table.Name), createColumnsList(table), escapePath(filepath.Base(f.Name())), stagedPrimaryKeyList(table), createPrimaryKeyList(table), updateColumnsList(table), insertColumnsList(table))

	if _, err := c.db.ExecContext(ctx, sql); err != nil {
		return fmt.Errorf("failed to merge file into table: %s: %w", sql, err)
	}

	return nil
}

func createColumnsList(table *schema.Table) string {
	// creates a string like:
	// $1['col1']::TEXT as "COL1", $1['col2']::NUMBER as "COL2", $1['col3']::TIMESTAMP_TZ as "COL3"
	columns := make([]string, 0, len(table.Columns))
	for _, col := range table.Columns {
		columns = append(columns, fmt.Sprintf("%s as %s", stagedColumn(col), sanitizeColumn(col.Name)))
	}
	return strings.Join(columns, ",")
}

func stagedPrimaryKeyList(table *schema.Table) string {
	// creates a string like:
	// $1['col1']::TEXT, $1['col2']::NUMBER
	columns := make([]string, 0, len(table.PrimaryKeys()))
	for _, col := range table.Columns {
		if col.PrimaryKey {
			columns = append(columns, stagedColumn(col))
		}
	}
	return strings.Join(columns, ",")
}

func stagedColumn(col schema.Column) string {
	return fmt.Sprintf("$1[%s]::%s", quoteStringLiteral(col.Name), SchemaTypeToSnowflake(col.Type))
}

func createPrimaryKeyList(table *schema.Table) string {
	// creates a string like:
	// source."COL1"=dest."COL1" AND source."COL2"=dest."COL2" AND source."COL3"=dest."COL3"
	columns := make([]string, 0, len(table.PrimaryKeys()))
	for _, col := range table.PrimaryKeys() {
		columns = append(columns, fmt.Sprintf("source.%s=dest.%s", sanitizeColumn(col), sanitizeColumn(col)))
	}
	return strings.Join(columns, " AND ")
}

func updateColumnsList(table *schema.Table) string {
	// creates an update string like:
	// UPDATE SET "COL1"=source."COL1", "COL2"=source."COL2", "COL3"=source."COL3"
	columns := make([]string, 0, len(table.Columns))
	for _, col := range table.Columns {
		columns = append(columns, fmt.Sprintf("%s=source.%s", sanitizeColumn(col.Name), sanitizeColumn(col.Name)))
	}
	return fmt.Sprintf(" UPDATE SET %s ", strings.Join(columns, ","))
}

func insertColumnsList(table *schema.Table) string {
	// creates a string like:
	// INSERT ("COL1", "COL2", "COL3") VALUES (source."COL1", source."COL2", source."COL3")
	names, values := make([]string, 0, len(table.Columns)), make([]string, 0, len(table.Columns))
	for _, col := range table.Columns {
		names = append(names, sanitizeColumn(col.Name))
		values = append(values, "source."+sanitizeColumn(col.Name))
	}

	return fmt.Sprintf("INSERT (%s) VALUES (%s)", strings.Join(names, ", "), strings.Join(values, ", "))
}

func stageFilePattern(tableName string) string {
	return unsafeFileNameChars.ReplaceAllString(tableName, "_") + ".json.*"
}

func quoteStringLiteral(value string) string {
	return "'" + stringLiteralEscaper.Replace(value) + "'"
}

func (c *Client) setupWrite(ctx context.Context) error {
	var setupErr error
	// Use `if not exists` rather than `create or replace`, which would wipe the staged files of concurrent syncs sharing the stage.
	c.setupWriteOnce.Do(func() {
		if _, err := c.db.ExecContext(ctx, createFileFormatIfNotExists); err != nil {
			setupErr = fmt.Errorf("failed to create file format %s: %w", createFileFormatIfNotExists, err)
			return
		}
		if _, err := c.db.ExecContext(ctx, createStageIfNotExists); err != nil {
			setupErr = fmt.Errorf("failed to create stage %s: %w", createStageIfNotExists, err)
		}
	})
	return setupErr
}
