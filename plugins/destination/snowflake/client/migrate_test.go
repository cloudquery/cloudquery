package client

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"github.com/apache/arrow-go/v18/arrow"
	"github.com/apache/arrow-go/v18/arrow/array"
	"github.com/apache/arrow-go/v18/arrow/memory"
	"github.com/cloudquery/plugin-sdk/v4/message"
	"github.com/cloudquery/plugin-sdk/v4/schema"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestMigrateAddExistingColumnToPrimaryKey(t *testing.T) {
	t.Parallel()
	dsn := snowflakeTestDSN(t)

	for _, tc := range []struct {
		name            string
		force           bool
		subscriptionIDs []*string
		keyNotNull      bool
	}{
		{name: "safe", force: false, subscriptionIDs: []*string{new("sub-a"), new("sub-b")}},
		{name: "forced", force: true, subscriptionIDs: []*string{new("sub-a"), new("sub-b")}},
		{name: "null subscription_id", force: false, subscriptionIDs: []*string{new("sub-a"), nil}},
		{name: "source marks key columns not null", force: false, subscriptionIDs: []*string{new("sub-a"), new("sub-b")}, keyNotNull: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			c := newLiveTestClient(t, dsn)

			oldTable := &schema.Table{
				Name: "cq_test_migrate_pk_join_" + strings.ReplaceAll(uuid.NewString(), "-", ""),
				Columns: []schema.Column{
					{Name: "subscription_id", Type: arrow.BinaryTypes.String},
					{Name: "id", Type: arrow.BinaryTypes.String, PrimaryKey: true, NotNull: tc.keyNotNull},
				},
			}
			t.Cleanup(func() { require.NoError(t, c.dropTable(context.Background(), oldTable.Name)) })
			require.NoError(t, c.MigrateTables(ctx, message.WriteMigrateTables{{Table: oldTable}}))
			require.NoError(t, insertStringRows(ctx, c, oldTable, [][]*string{
				{tc.subscriptionIDs[0], new("event-1")},
				{tc.subscriptionIDs[1], new("event-2")},
			}))

			newTable := oldTable.Copy(nil)
			newTable.Columns[0].PrimaryKey = true
			newTable.Columns[0].NotNull = tc.keyNotNull
			for range 2 {
				require.NoError(t, c.MigrateTables(ctx, message.WriteMigrateTables{{Table: newTable.Copy(nil), MigrateForce: tc.force}}))
				require.Equal(t, "ID,SUBSCRIPTION_ID", primaryKeyColumns(ctx, t, c, newTable.Name))
			}

			require.Equal(t, 2, rowCount(ctx, t, c, newTable.Name, "TRUE"))
			require.Equal(t, countNil(tc.subscriptionIDs), rowCount(ctx, t, c, newTable.Name, `"SUBSCRIPTION_ID" IS NULL`))
		})
	}
}

func TestMigrateRemoveColumnFromPrimaryKey(t *testing.T) {
	t.Parallel()
	dsn := snowflakeTestDSN(t)

	for _, tc := range []struct {
		name  string
		force bool
	}{
		{name: "safe", force: false},
		{name: "forced", force: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			c := newLiveTestClient(t, dsn)

			oldTable := &schema.Table{
				Name: "cq_test_migrate_pk_leave_" + strings.ReplaceAll(uuid.NewString(), "-", ""),
				Columns: []schema.Column{
					{Name: "id", Type: arrow.BinaryTypes.String, PrimaryKey: true},
					{Name: "region", Type: arrow.BinaryTypes.String, PrimaryKey: true},
				},
			}
			t.Cleanup(func() { require.NoError(t, c.dropTable(context.Background(), oldTable.Name)) })
			require.NoError(t, c.MigrateTables(ctx, message.WriteMigrateTables{{Table: oldTable}}))
			require.NoError(t, insertStringRows(ctx, c, oldTable, [][]*string{{new("event-1"), new("us-east-1")}, {new("event-2"), new("eu-west-1")}}))

			newTable := oldTable.Copy(nil)
			newTable.Columns[0].PrimaryKey = false
			for range 2 {
				require.NoError(t, c.MigrateTables(ctx, message.WriteMigrateTables{{Table: newTable.Copy(nil), MigrateForce: tc.force}}))
				require.Equal(t, "REGION", primaryKeyColumns(ctx, t, c, newTable.Name))
			}
			require.Equal(t, 2, rowCount(ctx, t, c, newTable.Name, "TRUE"))
		})
	}
}

func TestMigrateRemovePrimaryKeyColumn(t *testing.T) {
	t.Parallel()
	dsn := snowflakeTestDSN(t)

	for _, tc := range []struct {
		name            string
		force           bool
		repeatMigration bool
	}{
		{name: "safe, not null key", force: false},
		{name: "forced, not null key", force: true},
		{name: "safe, nullable key after repeat migration", force: false, repeatMigration: true},
		{name: "forced, nullable key after repeat migration", force: true, repeatMigration: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			c := newLiveTestClient(t, dsn)

			oldTable := &schema.Table{
				Name: "cq_test_migrate_pk_remove_" + strings.ReplaceAll(uuid.NewString(), "-", ""),
				Columns: []schema.Column{
					{Name: "id", Type: arrow.BinaryTypes.String, PrimaryKey: true},
					{Name: "region", Type: arrow.BinaryTypes.String, PrimaryKey: true},
				},
			}
			t.Cleanup(func() { require.NoError(t, c.dropTable(context.Background(), oldTable.Name)) })
			require.NoError(t, c.MigrateTables(ctx, message.WriteMigrateTables{{Table: oldTable}}))
			if tc.repeatMigration {
				require.NoError(t, c.MigrateTables(ctx, message.WriteMigrateTables{{Table: oldTable.Copy(nil)}}))
			}
			require.NoError(t, insertStringRows(ctx, c, oldTable, [][]*string{{new("event-1"), new("us-east-1")}, {new("event-2"), new("eu-west-1")}}))

			newTable := oldTable.Copy(nil)
			newTable.Columns = newTable.Columns[1:]
			for range 2 {
				require.NoError(t, c.MigrateTables(ctx, message.WriteMigrateTables{{Table: newTable.Copy(nil), MigrateForce: tc.force}}))
				require.Equal(t, "REGION", primaryKeyColumns(ctx, t, c, newTable.Name))
			}
			require.NoError(t, insertStringRows(ctx, c, newTable, [][]*string{{new("ap-south-1")}}))
			require.Equal(t, 3, rowCount(ctx, t, c, newTable.Name, "TRUE"))
			require.Equal(t, 1, rowCount(ctx, t, c, newTable.Name, `"ID" IS NULL`))
		})
	}
}

func TestMigrateAddNewColumnToPrimaryKey(t *testing.T) {
	t.Parallel()
	dsn := snowflakeTestDSN(t)

	for _, tc := range []struct {
		name  string
		force bool
	}{
		{name: "safe", force: false},
		{name: "forced", force: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			c := newLiveTestClient(t, dsn)

			oldTable := &schema.Table{
				Name: "cq_test_migrate_pk_new_column_" + strings.ReplaceAll(uuid.NewString(), "-", ""),
				Columns: []schema.Column{
					{Name: "id", Type: arrow.BinaryTypes.String, PrimaryKey: true},
					{Name: "region", Type: arrow.BinaryTypes.String, PrimaryKey: true},
				},
			}
			t.Cleanup(func() { require.NoError(t, c.dropTable(context.Background(), oldTable.Name)) })
			require.NoError(t, c.MigrateTables(ctx, message.WriteMigrateTables{{Table: oldTable}}))
			require.NoError(t, insertStringRows(ctx, c, oldTable, [][]*string{{new("event-1"), new("us-east-1")}}))

			newTable := oldTable.Copy(nil)
			newTable.Columns[1].PrimaryKey = false
			newTable.Columns = append(newTable.Columns, schema.Column{Name: "policy_id", Type: arrow.BinaryTypes.String, PrimaryKey: true})
			for range 2 {
				require.NoError(t, c.MigrateTables(ctx, message.WriteMigrateTables{{Table: newTable.Copy(nil), MigrateForce: tc.force}}))
				require.Equal(t, "ID,POLICY_ID", primaryKeyColumns(ctx, t, c, newTable.Name))
			}
			require.Equal(t, 1, rowCount(ctx, t, c, newTable.Name, `"POLICY_ID" IS NULL`))
		})
	}
}

func insertStringRows(ctx context.Context, c *Client, table *schema.Table, rows [][]*string) error {
	bldr := array.NewRecordBuilder(memory.DefaultAllocator, table.ToArrowSchema())
	defer bldr.Release()
	for _, row := range rows {
		for i, value := range row {
			field := bldr.Field(i).(*array.StringBuilder)
			if value == nil {
				field.AppendNull()
				continue
			}
			field.Append(*value)
		}
	}
	record := bldr.NewRecordBatch()
	defer record.Release()
	return c.WriteTableBatch(ctx, table.Name, message.WriteInserts{{Record: record}})
}

func TestMigrateRenamePrimaryKeyColumn(t *testing.T) {
	t.Parallel()
	dsn := snowflakeTestDSN(t)

	for _, tc := range []struct {
		name       string
		force      bool
		keyNotNull bool
	}{
		{name: "safe", force: false},
		{name: "forced", force: true},
		{name: "safe, source marks key columns not null", force: false, keyNotNull: true},
		{name: "forced, source marks key columns not null", force: true, keyNotNull: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			c := newLiveTestClient(t, dsn)

			oldTable := &schema.Table{
				Name: "cq_test_migrate_pk_rename_" + strings.ReplaceAll(uuid.NewString(), "-", ""),
				Columns: []schema.Column{
					{Name: "id", Type: arrow.BinaryTypes.String, PrimaryKey: true, NotNull: tc.keyNotNull},
					{Name: "region", Type: arrow.BinaryTypes.String, PrimaryKey: true, NotNull: tc.keyNotNull},
				},
			}
			t.Cleanup(func() { require.NoError(t, c.dropTable(context.Background(), oldTable.Name)) })
			require.NoError(t, c.MigrateTables(ctx, message.WriteMigrateTables{{Table: oldTable}}))
			require.True(t, columnNotNull(ctx, t, c, oldTable.Name, "ID"))
			require.NoError(t, insertStringRows(ctx, c, oldTable, [][]*string{{new("event-1"), new("us-east-1")}, {new("event-2"), new("eu-west-1")}}))

			newTable := oldTable.Copy(nil)
			newTable.Columns = append(newTable.Columns[1:], schema.Column{Name: "policy_id", Type: arrow.BinaryTypes.String, PrimaryKey: true, NotNull: tc.keyNotNull})
			for range 2 {
				require.NoError(t, c.MigrateTables(ctx, message.WriteMigrateTables{{Table: newTable.Copy(nil), MigrateForce: tc.force}}))
				require.Equal(t, "POLICY_ID,REGION", primaryKeyColumns(ctx, t, c, newTable.Name))
			}
			require.Equal(t, 2, rowCount(ctx, t, c, newTable.Name, `"ID" IS NOT NULL AND "POLICY_ID" IS NULL`))

			for range 2 {
				require.NoError(t, insertStringRows(ctx, c, newTable, [][]*string{{new("us-east-1"), new("policy-1")}}))
			}
			require.Equal(t, 3, rowCount(ctx, t, c, newTable.Name, "TRUE"))
			require.Equal(t, 1, rowCount(ctx, t, c, newTable.Name, `"ID" IS NULL AND "POLICY_ID" = 'policy-1'`))
		})
	}
}

func TestAutoMigrateAddsNewKeyColumnBeforePrimaryKey(t *testing.T) {
	oldTable := &schema.Table{Name: "events", Columns: schema.ColumnList{
		{Name: "id", Type: arrow.BinaryTypes.String, PrimaryKey: true, NotNull: true},
		{Name: "region", Type: arrow.BinaryTypes.String, PrimaryKey: true},
	}}
	policyID := schema.Column{Name: "policy_id", Type: arrow.BinaryTypes.String, PrimaryKey: true}

	for _, tc := range []struct {
		name    string
		columns schema.ColumnList
		want    []recordedStatement
	}{
		{
			name:    "key column renamed",
			columns: schema.ColumnList{oldTable.Columns[1], policyID},
			want: []recordedStatement{
				{query: `alter table "EVENTS" add column "POLICY_ID" text`},
				{query: `alter table "EVENTS" alter column "ID" drop not null`},
				{query: `alter table "EVENTS" drop primary key`},
				{query: `alter table "EVENTS" add constraint "EVENTS_PK" primary key("REGION","POLICY_ID")`},
			},
		},
		{
			name: "new not null column joins the key",
			columns: schema.ColumnList{oldTable.Columns[0], oldTable.Columns[1], {
				Name: "policy_id", Type: arrow.BinaryTypes.String, PrimaryKey: true, NotNull: true,
			}},
			want: []recordedStatement{
				{query: `alter table "EVENTS" add column "POLICY_ID" text`},
				{query: `alter table "EVENTS" drop primary key`},
				{query: `alter table "EVENTS" add constraint "EVENTS_PK" primary key("ID","REGION","POLICY_ID")`},
			},
		},
		{
			name:    "new column joins the key",
			columns: schema.ColumnList{oldTable.Columns[0], oldTable.Columns[1], policyID},
			want: []recordedStatement{
				{query: `alter table "EVENTS" add column "POLICY_ID" text`},
				{query: `alter table "EVENTS" drop primary key`},
				{query: `alter table "EVENTS" add constraint "EVENTS_PK" primary key("ID","REGION","POLICY_ID")`},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, rec := newRecordingClient(t)
			newTable := &schema.Table{Name: "events", Columns: tc.columns}
			changes := getTableChangesCaseInsensitive(newTable, oldTable)

			require.True(t, canAutoMigrate(changes))
			require.NoError(t, c.autoMigrateTable(context.Background(), newTable, oldTable, constraintMap{}, changes))
			require.Equal(t, tc.want, rec.statements())
		})
	}
}

func TestAutoMigratePrimaryKeyErrorOmitsForcedMode(t *testing.T) {
	c, rec := newRecordingClient(t)
	rec.failOn = "add constraint"
	oldTable := &schema.Table{Name: "events", Columns: schema.ColumnList{{Name: "id", Type: arrow.BinaryTypes.String, PrimaryKey: true}}}
	newTable := &schema.Table{Name: "events", Columns: schema.ColumnList{{Name: "policy_id", Type: arrow.BinaryTypes.String, PrimaryKey: true}}}

	err := c.autoMigrateTable(context.Background(), newTable, oldTable, constraintMap{}, getTableChangesCaseInsensitive(newTable, oldTable))
	require.ErrorContains(t, err, "migrate manually")
	require.NotContains(t, err.Error(), "forced")
}

func TestMigratePrimaryKeyChangeWithTypeChange(t *testing.T) {
	t.Parallel()
	dsn := snowflakeTestDSN(t)

	for _, tc := range []struct {
		name               string
		force              bool
		wantPrimaryKey     string
		wantType           string
		wantMigrationError bool
	}{
		{name: "safe", force: false, wantPrimaryKey: "ID", wantType: "NUMBER", wantMigrationError: true},
		{name: "forced", force: true, wantPrimaryKey: "ID,SUBSCRIPTION_ID", wantType: "VARCHAR"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			c := newLiveTestClient(t, dsn)

			oldTable := &schema.Table{
				Name: "cq_test_migrate_pk_type_" + strings.ReplaceAll(uuid.NewString(), "-", ""),
				Columns: []schema.Column{
					{Name: "id", Type: arrow.BinaryTypes.String, PrimaryKey: true},
					{Name: "subscription_id", Type: arrow.PrimitiveTypes.Int64},
				},
			}
			t.Cleanup(func() { require.NoError(t, c.dropTable(context.Background(), oldTable.Name)) })
			require.NoError(t, c.MigrateTables(ctx, message.WriteMigrateTables{{Table: oldTable}}))

			newTable := oldTable.Copy(nil)
			newTable.Columns[1] = schema.Column{Name: "subscription_id", Type: arrow.BinaryTypes.String, PrimaryKey: true}
			err := c.MigrateTables(ctx, message.WriteMigrateTables{{Table: newTable, MigrateForce: tc.force}})
			if tc.wantMigrationError {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			require.Equal(t, tc.wantPrimaryKey, primaryKeyColumns(ctx, t, c, oldTable.Name))
			require.Equal(t, tc.wantType, columnType(ctx, t, c, oldTable.Name, "SUBSCRIPTION_ID"))
		})
	}
}

func TestCanAutoMigratePrimaryKeyColumnRemoval(t *testing.T) {
	removedNotNullKey := schema.TableColumnChange{
		Type:       schema.TableColumnChangeTypeRemove,
		ColumnName: "id",
		Previous:   schema.Column{Name: "id", Type: arrow.BinaryTypes.String, PrimaryKey: true, NotNull: true},
	}
	removedNullableKey := removedNotNullKey
	removedNullableKey.Previous.NotNull = false
	addedKey := schema.TableColumnChange{
		Type:       schema.TableColumnChangeTypeAdd,
		ColumnName: "policy_id",
		Current:    schema.Column{Name: "policy_id", Type: arrow.BinaryTypes.String, PrimaryKey: true},
	}

	require.True(t, canAutoMigrate([]schema.TableColumnChange{removedNotNullKey}))
	require.True(t, canAutoMigrate([]schema.TableColumnChange{removedNullableKey}))
	require.True(t, canAutoMigrate([]schema.TableColumnChange{removedNullableKey, addedKey}))
	require.True(t, canAutoMigrate([]schema.TableColumnChange{removedNotNullKey, addedKey}))
}

func TestCanAutoMigrateRejectsTypeChange(t *testing.T) {
	joinsKeyWithNewType := schema.TableColumnChange{
		Type:       schema.TableColumnChangeTypeUpdate,
		ColumnName: "subscription_id",
		Previous:   schema.Column{Name: "subscription_id", Type: arrow.PrimitiveTypes.Int64},
		Current:    schema.Column{Name: "subscription_id", Type: arrow.BinaryTypes.String, PrimaryKey: true},
	}
	dropsNotNullWithNewType := schema.TableColumnChange{
		Type:       schema.TableColumnChangeTypeUpdate,
		ColumnName: "subscription_id",
		Previous:   schema.Column{Name: "subscription_id", Type: arrow.PrimitiveTypes.Int64, NotNull: true},
		Current:    schema.Column{Name: "subscription_id", Type: arrow.BinaryTypes.String},
	}
	joinsKey := joinsKeyWithNewType
	joinsKey.Previous.Type = arrow.BinaryTypes.String

	require.False(t, canAutoMigrate([]schema.TableColumnChange{joinsKeyWithNewType}))
	require.False(t, canAutoMigrate([]schema.TableColumnChange{dropsNotNullWithNewType}))
	require.True(t, canAutoMigrate([]schema.TableColumnChange{joinsKey}))
}

func columnNotNull(ctx context.Context, t *testing.T, c *Client, tableName, column string) bool {
	t.Helper()
	query := `DESC TABLE ` + sanitizeTable(tableName) + ` ->> SELECT "null?" FROM $1 WHERE "name" = '` + column + `'`
	var nullable string
	require.NoError(t, c.db.QueryRowContext(ctx, query).Scan(&nullable))
	return nullable == "N"
}

func columnType(ctx context.Context, t *testing.T, c *Client, tableName, column string) string {
	t.Helper()
	query := `DESC TABLE ` + sanitizeTable(tableName) + ` ->> SELECT SPLIT_PART("type", '(', 1) FROM $1 WHERE "name" = '` + column + `'`
	var columnType string
	require.NoError(t, c.db.QueryRowContext(ctx, query).Scan(&columnType))
	return columnType
}

func primaryKeyColumns(ctx context.Context, t *testing.T, c *Client, tableName string) string {
	t.Helper()
	query := `SHOW PRIMARY KEYS IN TABLE ` + sanitizeTable(tableName) + ` ->> SELECT LISTAGG("column_name", ',') WITHIN GROUP (ORDER BY "column_name") FROM $1`
	var columns sql.NullString
	require.NoError(t, c.db.QueryRowContext(ctx, query).Scan(&columns))
	return columns.String
}

func rowCount(ctx context.Context, t *testing.T, c *Client, tableName, condition string) int {
	t.Helper()
	var count int
	require.NoError(t, c.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+sanitizeTable(tableName)+" WHERE "+condition).Scan(&count))
	return count
}

func countNil(values []*string) int {
	count := 0
	for _, value := range values {
		if value == nil {
			count++
		}
	}
	return count
}

func TestPrimaryKeyPlan(t *testing.T) {
	column := func(name string, primaryKey bool) schema.Column {
		return schema.Column{Name: name, Type: arrow.BinaryTypes.String, PrimaryKey: primaryKey}
	}
	cqID := func(primaryKey bool) schema.Column {
		c := schema.CqIDColumn
		c.PrimaryKey = primaryKey
		return c
	}

	for _, tc := range []struct {
		name         string
		existing     schema.ColumnList
		desired      schema.ColumnList
		wantDrop     bool
		wantAdd      bool
		wantBehavior string
	}{
		{
			name:         "column joins the key",
			existing:     schema.ColumnList{column("id", true), column("region", false)},
			desired:      schema.ColumnList{column("id", true), column("region", true)},
			wantDrop:     true,
			wantAdd:      true,
			wantBehavior: behaviorReplacePK,
		},
		{
			name:         "column leaves the key",
			existing:     schema.ColumnList{column("id", true), column("region", true)},
			desired:      schema.ColumnList{column("id", true), column("region", false)},
			wantDrop:     true,
			wantAdd:      true,
			wantBehavior: behaviorReplacePK,
		},
		{
			name:         "key column removed",
			existing:     schema.ColumnList{column("id", true), column("region", true)},
			desired:      schema.ColumnList{column("region", true)},
			wantDrop:     true,
			wantAdd:      true,
			wantBehavior: behaviorReplacePK,
		},
		{
			name:         "key added to a table with no key",
			existing:     schema.ColumnList{column("id", false)},
			desired:      schema.ColumnList{column("id", true)},
			wantAdd:      true,
			wantBehavior: behaviorAddPK,
		},
		{
			name:         "whole key dropped",
			existing:     schema.ColumnList{column("id", true), column("region", true)},
			desired:      schema.ColumnList{column("id", false), column("region", false)},
			wantDrop:     true,
			wantBehavior: behaviorDropPK,
		},
		{
			name:         "new key column",
			existing:     schema.ColumnList{column("id", true)},
			desired:      schema.ColumnList{column("id", true), column("policy_id", true)},
			wantDrop:     true,
			wantAdd:      true,
			wantBehavior: behaviorReplacePK,
		},
		{
			name:         "key column renamed",
			existing:     schema.ColumnList{column("id", true)},
			desired:      schema.ColumnList{column("policy_id", true)},
			wantDrop:     true,
			wantAdd:      true,
			wantBehavior: behaviorReplacePK,
		},
		{
			name:         "pk_mode switches to _cq_id",
			existing:     schema.ColumnList{cqID(false), column("id", true), column("region", true)},
			desired:      schema.ColumnList{cqID(true), column("id", false), column("region", false)},
			wantDrop:     true,
			wantAdd:      true,
			wantBehavior: behaviorReplacePK,
		},
		{
			name:         "pk_mode switches from _cq_id",
			existing:     schema.ColumnList{cqID(true), column("id", false), column("region", false)},
			desired:      schema.ColumnList{cqID(false), column("id", true), column("region", true)},
			wantDrop:     true,
			wantAdd:      true,
			wantBehavior: behaviorReplacePK,
		},
		{
			name:     "no key change",
			existing: schema.ColumnList{column("id", true)},
			desired:  schema.ColumnList{column("id", true), column("name", false)},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			existing := &schema.Table{Name: "t", Columns: tc.existing}
			desired := &schema.Table{Name: "t", Columns: tc.desired}
			changes := getTableChangesCaseInsensitive(desired, existing)

			drop, add := primaryKeyPlan(existing, desired, changes)
			require.Equal(t, tc.wantDrop, drop, "drop")
			require.Equal(t, tc.wantAdd, add, "add")

			require.Equal(t, tc.wantBehavior, primaryKeyBehavior(existing, desired, changes))
		})
	}
}
