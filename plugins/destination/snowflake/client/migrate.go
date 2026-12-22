package client

import (
	"context"
	"fmt"
	"strings"

	"github.com/apache/arrow-go/v18/arrow"
	"github.com/cloudquery/plugin-sdk/v4/message"
	"github.com/cloudquery/plugin-sdk/v4/schema"
	"golang.org/x/sync/errgroup"
)

func (c *Client) MigrateTables(ctx context.Context, msgs message.WriteMigrateTables) error {
	safeTables := make(map[string]bool, len(msgs))
	tables := make(schema.Tables, 0, len(msgs))
	for _, msg := range msgs {
		// Switch to effective types
		for i, col := range msg.Table.Columns {
			msg.Table.Columns[i].Type = effectiveType(col.Type)
		}

		tables = append(tables, msg.Table)
		safeTables[msg.Table.Name] = !msg.MigrateForce
	}

	existingTables, uniques, err := c.getTableInfo(ctx, tables.TableNames())
	if err != nil {
		return fmt.Errorf("failed to get list of tables: %w", err)
	}

	nonAutoMigratableTables := c.nonAutoMigratableTables(tables, existingTables, safeTables)
	if len(nonAutoMigratableTables) > 0 {
		return fmt.Errorf("\nCan't migrate tables automatically, migrate manually or consider using 'migrate_mode: forced'. Non auto migratable tables changes:\n\n%s", schema.GetChangesSummary(nonAutoMigratableTables))
	}

	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(c.spec.MigrateConcurrency)

	for _, table := range tables {
		table := table

		g.Go(func() error {
			c.logger.Info().Str("table", table.Name).Msg("Migrating table")
			if len(table.Columns) == 0 {
				c.logger.Info().Str("table", table.Name).Msg("Table with no columns, skipping")
				return nil
			}
			existingTable := existingTables.Get(strings.ToUpper(table.Name))
			if existingTable == nil {
				c.logger.Debug().Str("table", table.Name).Msg("Table doesn't exist, creating")
				return c.createTableIfNotExist(ctx, table)
			}

			changes := getTableChangesCaseInsensitive(table, existingTable)
			if canAutoMigrate(changes) {
				c.logger.Info().Str("table", table.Name).Msg("Table exists, auto-migrating")
				if err := c.autoMigrateTable(ctx, table, existingTable, uniques, changes); err != nil {
					return err
				}
			} else {
				c.logger.Info().Str("table", table.Name).Msg("Table exists, force migration required")
				if err := c.dropTable(ctx, table.Name); err != nil {
					return err
				}
				if err := c.createTableIfNotExist(ctx, table); err != nil {
					return err
				}
			}
			return nil
		})
	}
	return g.Wait()
}

func (c *Client) autoMigrateTable(ctx context.Context, table, existingTable *schema.Table, uniques constraintMap, changes []schema.TableColumnChange) error {
	// The primary key can include new columns, so they must exist before the key changes
	for _, change := range changes {
		if change.Type == schema.TableColumnChangeTypeAdd {
			if err := c.addColumn(ctx, table.Name, change.Current); err != nil {
				return err
			}
		}
	}

	for _, change := range changes {
		if change.Type == schema.TableColumnChangeTypeRemove && change.Previous.PrimaryKey && change.Previous.NotNull {
			if err := c.alterColumnDropNotNull(ctx, table.Name, change.Previous); err != nil {
				return err
			}
		}
	}

	dropPK, addPK := primaryKeyPlan(existingTable, table, changes)
	if dropPK {
		if err := c.alterTableDropPK(ctx, table.Name); err != nil {
			return err
		}
	}
	if addPK {
		if err := c.alterTableAddPK(ctx, table.Name, table.PrimaryKeys()); err != nil {
			summary := schema.GetChangesSummary(map[string][]schema.TableColumnChange{table.Name: changes})
			return fmt.Errorf("\nCan't migrate this table automatically, migrate manually. Changes for table:\n\n%s\nError encountered while auto migrating: %v", summary, err)
		}
	}

	for _, change := range changes {
		//exhaustive:enforce
		switch change.Type {
		case schema.TableColumnChangeTypeUnknown, schema.TableColumnChangeTypeMoveToCQOnly, schema.TableColumnChangeTypeRemove, schema.TableColumnChangeTypeAdd:
			continue
		case schema.TableColumnChangeTypeRemoveUniqueConstraint:
			if err := c.alterColumnDropUniqueConstraint(ctx, table, uniques, change); err != nil {
				return err
			}
		case schema.TableColumnChangeTypeUpdate:
			if change.Current.NotNull != change.Previous.NotNull && !change.Current.NotNull {
				if err := c.alterColumnDropNotNull(ctx, table.Name, change.Current); err != nil {
					return err
				}
			}
			// PK changes are already handled above
		}
	}
	return nil
}

func (c *Client) addColumn(ctx context.Context, tableName string, column schema.Column) error {
	c.logger.Info().Str("table", tableName).Str("column", column.Name).Msg("Column doesn't exist, creating")
	columnType := SchemaTypeToSnowflake(column.Type)
	sql := "alter table " + sanitizeTable(tableName) + " add column " + sanitizeColumn(column.Name) + " " + columnType
	// Existing rows have no value for a new key column, so it stays nullable
	if column.NotNull && !column.PrimaryKey {
		sql += " not null"
	}
	if column.Unique {
		sql += " constraint " + sanitizeColumn(uniqueConstraintName(tableName, column.Name)) + " unique"
	}
	if _, err := c.db.ExecContext(ctx, sql); err != nil {
		return fmt.Errorf("failed to add column %s on table %s: %w", column.Name, tableName, err)
	}
	return nil
}

func (c *Client) alterColumnDropNotNull(ctx context.Context, tableName string, column schema.Column) error {
	c.logger.Info().Str("table", tableName).Str("column", column.Name).Msg("Dropping NOT NULL from column")
	sql := "alter table " + sanitizeTable(tableName) + " alter column " + sanitizeColumn(column.Name) + " drop not null"
	if _, err := c.db.ExecContext(ctx, sql); err != nil {
		return fmt.Errorf("failed to drop NOT NULL for column %s on table %s: %w", column.Name, tableName, err)
	}
	return nil
}

func (c *Client) alterColumnDropUniqueConstraint(ctx context.Context, table *schema.Table, uniques constraintMap, change schema.TableColumnChange) error {
	cols := uniques.ByNameForTable(table.Name)
	if len(cols) == 0 {
		c.logger.Debug().Str("table", table.Name).Msg("failed to find unique constraints for table")
		return nil
	}
	constName := cols.ConstraintNameForColumns([]string{change.ColumnName})
	if constName == "" {
		c.logger.Debug().Str("table", table.Name).Str("column", change.ColumnName).Msg("failed to find unique constraint on column for table")
		return nil
	}

	newDefaultName := uniqueConstraintName(table.Name, change.ColumnName)
	if !strings.HasPrefix(constName, "SYS_CONSTRAINT_") && !strings.EqualFold(newDefaultName, constName) {
		// If it is using a unique constraint that is not default it means CQ didn't create it so we shouldn't drop it
		c.logger.Warn().Str("table", table.Name).Str("column", change.ColumnName).Str("constraint", constName).Msg("unique constraint name not recognized, skipping drop")
		return nil
	}

	sql := "alter table " + sanitizeTable(table.Name) + " drop unique (" + sanitizeColumn(change.ColumnName) + ")"
	if _, err := c.db.ExecContext(ctx, sql); err != nil {
		return fmt.Errorf("failed to drop unique on column %s on table %s: %w", change.ColumnName, table.Name, err)
	}
	return nil
}

func (c *Client) alterTableAddPK(ctx context.Context, tableName string, columnNames []string) error {
	c.logger.Info().Str("table", tableName).Strs("columns", columnNames).Msg("Adding PRIMARY KEY to column")
	pkeyName := pkName(tableName)

	sanCols := make([]string, len(columnNames))
	for i, col := range columnNames {
		sanCols[i] = sanitizeColumn(col)
	}

	sql := "alter table " + sanitizeTable(tableName) + " add constraint " + sanitizeColumn(pkeyName) + " primary key(" + strings.Join(sanCols, ",") + ")"
	if _, err := c.db.ExecContext(ctx, sql); err != nil {
		plural := map[bool]string{true: "s", false: ""}[len(columnNames) > 1]
		return fmt.Errorf("failed to add PRIMARY KEY for column%s %s: %w", plural, strings.Join(columnNames, ","), err)
	}
	return nil
}

func (c *Client) alterTableDropPK(ctx context.Context, tableName string) error {
	c.logger.Info().Str("table", tableName).Msg("Dropping PRIMARY KEY from table")

	if _, err := c.db.ExecContext(ctx, "alter table "+sanitizeTable(tableName)+" drop primary key"); err != nil {
		return fmt.Errorf("failed to drop PRIMARY KEY on table %s: %w", tableName, err)
	}
	return nil
}

func (c *Client) createTableIfNotExist(ctx context.Context, table *schema.Table) error {
	var sb strings.Builder
	sb.WriteString("create table if not exists " + sanitizeTable(table.Name) + " (")
	totalColumns := len(table.Columns)

	primaryKeys := []string{}
	for i, col := range table.Columns {
		sfType := SchemaTypeToSnowflake(col.Type)
		fieldDef := sanitizeColumn(col.Name) + " " + sfType
		if col.NotNull {
			fieldDef += " not null"
		}
		if col.Unique {
			fieldDef += " constraint " + sanitizeColumn(uniqueConstraintName(table.Name, col.Name)) + " unique"
		}

		sb.WriteString(fieldDef)
		if i != totalColumns-1 {
			sb.WriteString(",")
		}
		if col.PrimaryKey {
			primaryKeys = append(primaryKeys, sanitizeColumn(col.Name))
		}
	}

	if len(primaryKeys) > 0 {
		// add composite PK constraint on primary key columns
		sb.WriteString(", constraint ")
		sb.WriteString(sanitizeColumn(pkName(table.Name)))
		sb.WriteString(" primary key (")
		sb.WriteString(strings.Join(primaryKeys, ","))
		sb.WriteString(")")
	}
	sb.WriteString(")")

	_, err := c.db.ExecContext(ctx, sb.String())
	if err != nil {
		c.logger.Error().Err(err).Str("table", table.Name).Str("query", sb.String()).Msg("Failed to create table")
		return fmt.Errorf("failed to create table %s: %w"+sb.String(), table.Name, err)
	}

	return nil
}

func (c *Client) dropTable(ctx context.Context, tableName string) error {
	c.logger.Info().Str("table", tableName).Msg("Dropping table")
	if _, err := c.db.ExecContext(ctx, "drop table "+sanitizeTable(tableName)); err != nil {
		return fmt.Errorf("failed to drop table %s: %w", tableName, err)
	}
	return nil
}

func (*Client) nonAutoMigratableTables(tables schema.Tables, existingTables schema.Tables, safeTables map[string]bool) map[string][]schema.TableColumnChange {
	result := make(map[string][]schema.TableColumnChange)
	for _, t := range tables {
		existingTable := existingTables.Get(strings.ToUpper(t.Name))
		if existingTable == nil {
			continue
		}
		changes := getTableChangesCaseInsensitive(t, existingTable)
		if safeTables[t.Name] && !canAutoMigrate(changes) {
			result[t.Name] = changes
		}
	}
	return result
}

func primaryKeyPlan(existing, desired *schema.Table, changes []schema.TableColumnChange) (drop, add bool) {
	var joinsKey, leavesKey bool
	for _, change := range changes {
		switch change.Type {
		case schema.TableColumnChangeTypeAdd:
			joinsKey = joinsKey || change.Current.PrimaryKey
		case schema.TableColumnChangeTypeRemove:
			leavesKey = leavesKey || change.Previous.PrimaryKey
		case schema.TableColumnChangeTypeUpdate:
			joinsKey = joinsKey || (!change.Previous.PrimaryKey && change.Current.PrimaryKey)
			leavesKey = leavesKey || (change.Previous.PrimaryKey && !change.Current.PrimaryKey)
		}
	}
	if !joinsKey && !leavesKey {
		return false, false
	}
	replacesKey := joinsKey && len(existing.PrimaryKeys()) > 0
	drop = leavesKey || replacesKey
	add = len(desired.PrimaryKeys()) > 0
	return drop, add
}

func canAutoMigrate(changes []schema.TableColumnChange) bool {
	for _, change := range changes {
		if !canAutoMigrateChange(change) {
			return false
		}
	}
	return true
}

func canAutoMigrateChange(change schema.TableColumnChange) bool {
	//exhaustive:enforce
	switch change.Type {
	case schema.TableColumnChangeTypeAdd:
		return change.Current.PrimaryKey || !change.Current.NotNull
	case schema.TableColumnChangeTypeRemove:
		return change.Previous.PrimaryKey || !change.Previous.NotNull
	case schema.TableColumnChangeTypeMoveToCQOnly, schema.TableColumnChangeTypeRemoveUniqueConstraint:
		return true
	case schema.TableColumnChangeTypeUpdate:
		if !arrow.TypeEqual(change.Previous.Type, change.Current.Type) {
			return false
		}
		dropsNotNull := change.Previous.NotNull != change.Current.NotNull && !change.Current.NotNull
		changesPrimaryKey := change.Previous.PrimaryKey != change.Current.PrimaryKey
		return dropsNotNull || changesPrimaryKey
	default:
		return false
	}
}

func sanitizeColumn(name string) string {
	return quoteIdentifier(name)
}

func sanitizeTable(name string) string {
	return quoteIdentifier(name)
}

func quoteIdentifier(name string) string {
	return `"` + strings.ReplaceAll(strings.ToUpper(name), `"`, `""`) + `"`
}

func uniqueConstraintName(tableName, columnName string) string {
	return tableName + "_" + columnName + "_key"
}

func pkName(tableName string) string {
	return tableName + "_pk"
}

// getTableChangesCaseInsensitive returns changes between two tables when `t` is the new one and `old` is the old one.
// This is a case-insensitive version of schema.Table.GetChanges to handle Snowflake's case insensitivity/ambiguity.
func getTableChangesCaseInsensitive(t, old *schema.Table) []schema.TableColumnChange {
	var changes []schema.TableColumnChange

	for _, c := range t.Columns {
		otherColumn := findColumn(old.Columns, c.Name)
		// A column was added to the table definition
		if otherColumn == nil {
			changes = append(changes, schema.TableColumnChange{
				Type:       schema.TableColumnChangeTypeAdd,
				ColumnName: c.Name,
				Current:    c,
			})
			continue
		}

		// Column type or options (e.g. PK, Not Null) changed in the new table definition
		if !arrow.TypeEqual(c.Type, otherColumn.Type) || notNullChanged(c, *otherColumn) || c.PrimaryKey != otherColumn.PrimaryKey {
			changes = append(changes, schema.TableColumnChange{
				Type:       schema.TableColumnChangeTypeUpdate,
				ColumnName: c.Name,
				Current:    c,
				Previous:   *otherColumn,
			})
		}

		// Unique constraint was removed
		if !c.Unique && otherColumn.Unique {
			changes = append(changes, schema.TableColumnChange{
				Type:       schema.TableColumnChangeTypeRemoveUniqueConstraint,
				ColumnName: c.Name,
				Previous:   *otherColumn,
			})
		}
	}
	// A column was removed from the table definition
	for _, c := range old.Columns {
		if findColumn(t.Columns, c.Name) == nil {
			changes = append(changes, schema.TableColumnChange{
				Type:       schema.TableColumnChangeTypeRemove,
				ColumnName: c.Name,
				Previous:   c,
			})
		}
	}
	return changes
}

func notNullChanged(current, previous schema.Column) bool {
	addsNotNullToPrimaryKey := current.PrimaryKey && current.NotNull && !previous.NotNull
	return current.NotNull != previous.NotNull && !addsNotNullToPrimaryKey
}

// findColumn is the case-insensitive version of schema.ColumnList.Get
func findColumn(c schema.ColumnList, name string) *schema.Column {
	for i := range c {
		if strings.EqualFold(c[i].Name, name) {
			return &c[i]
		}
	}
	return nil
}
