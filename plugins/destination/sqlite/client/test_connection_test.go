package client

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/cloudquery/plugin-sdk/v4/plugin"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTestConnection(t *testing.T) {
	dir := t.TempDir()

	existingDB := filepath.Join(dir, "existing.db")
	require.NoError(t, createDatabase(t, existingDB))

	notADB := filepath.Join(dir, "not-a-database.db")
	require.NoError(t, os.WriteFile(notADB, []byte("this is not a sqlite database"), 0644))

	readOnlyDir := filepath.Join(dir, "read-only")
	require.NoError(t, os.Mkdir(readOnlyDir, 0500))

	danglingLink := filepath.Join(dir, "dangling.db")
	require.NoError(t, os.Symlink(filepath.Join(dir, "dangling-target.db"), danglingLink))

	danglingLinkToMissingDir := filepath.Join(dir, "dangling-missing-dir.db")
	require.NoError(t, os.Symlink(filepath.Join(dir, "missing", "target.db"), danglingLinkToMissingDir))

	tests := []struct {
		name      string
		skip      bool
		specBytes []byte
		wantCode  string
	}{
		{
			name:      "invalid spec",
			specBytes: []byte("invalid"),
			wantCode:  codeInvalidSpec,
		},
		{
			name:      "missing connection string",
			specBytes: marshalSpec(t, &Spec{}),
			wantCode:  codeInvalidSpec,
		},
		{
			name:      "in-memory database",
			specBytes: marshalSpec(t, &Spec{ConnectionString: ":memory:"}),
		},
		{
			name:      "existing database",
			specBytes: marshalSpec(t, &Spec{ConnectionString: existingDB}),
		},
		{
			name:      "new database in an existing directory",
			specBytes: marshalSpec(t, &Spec{ConnectionString: filepath.Join(dir, "new.db")}),
		},
		{
			name:      "connection string with parameters",
			specBytes: marshalSpec(t, &Spec{ConnectionString: "file:" + existingDB + "?cache=shared"}),
		},
		{
			name:      "missing directory",
			specBytes: marshalSpec(t, &Spec{ConnectionString: filepath.Join(dir, "missing", "db.sql")}),
			wantCode:  codePathNotFound,
		},
		{
			name:      "file that is not a database",
			specBytes: marshalSpec(t, &Spec{ConnectionString: notADB}),
			wantCode:  codeInvalidDatabase,
		},
		{
			name:      "dangling symlink",
			skip:      runtime.GOOS == "windows",
			specBytes: marshalSpec(t, &Spec{ConnectionString: danglingLink}),
		},
		{
			name:      "dangling symlink to a missing directory",
			skip:      runtime.GOOS == "windows",
			specBytes: marshalSpec(t, &Spec{ConnectionString: danglingLinkToMissingDir}),
			wantCode:  codePathNotFound,
		},
		{
			name:      "localhost host",
			specBytes: marshalSpec(t, &Spec{ConnectionString: "file://localhost" + existingDB}),
		},
		{
			name:      "missing file in read-only mode",
			specBytes: marshalSpec(t, &Spec{ConnectionString: "file:" + filepath.Join(dir, "absent.db") + "?mode=ro"}),
			wantCode:  codePathNotFound,
		},
		{
			name:      "directory without write permission",
			skip:      runtime.GOOS == "windows" || os.Getuid() == 0,
			specBytes: marshalSpec(t, &Spec{ConnectionString: filepath.Join(readOnlyDir, "db.sql")}),
			wantCode:  codePermissionDenied,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.skip {
				t.Skip("not supported on this platform")
			}
			p := plugin.NewPlugin("sqlite", "development", New, plugin.WithConnectionTester(TestConnection))
			err := p.TestConnection(context.Background(), zerolog.Nop(), tt.specBytes)
			if tt.wantCode == "" {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			var connErr *plugin.TestConnError
			require.True(t, errors.As(err, &connErr))
			assert.Equal(t, tt.wantCode, connErr.Code)
		})
	}
}

func TestTestConnectionLeavesNoFileBehind(t *testing.T) {
	for _, tt := range []struct {
		name             string
		connectionString func(dir string) string
		wantError        bool
	}{
		{
			name:             "new database",
			connectionString: func(dir string) string { return filepath.Join(dir, "new.db") },
		},
		{
			name:             "parameters without a file prefix",
			connectionString: func(dir string) string { return filepath.Join(dir, "new.db") + "?_busy_timeout=5000" },
		},
		{
			name:             "escaped path",
			connectionString: func(dir string) string { return "file:" + filepath.Join(dir, "with%20space.db") },
		},
		{
			name:             "invalid escape",
			connectionString: func(dir string) string { return "file:" + filepath.Join(dir, "a%zz.db") },
		},
		{
			name:             "write ahead log",
			connectionString: func(dir string) string { return "file:" + filepath.Join(dir, "new.db") + "?_journal_mode=WAL" },
		},
		{
			name:             "write failure",
			connectionString: func(dir string) string { return "file:" + filepath.Join(dir, "new.db") + "?_query_only=1" },
			wantError:        true,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			specBytes := marshalSpec(t, &Spec{ConnectionString: tt.connectionString(dir)})

			err := TestConnection(context.Background(), zerolog.Nop(), specBytes)
			if tt.wantError {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}

			entries, err := os.ReadDir(dir)
			require.NoError(t, err)
			assert.Empty(t, entries)
		})
	}
}

func TestTestConnectionKeepsDanglingSymlink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("not supported on this platform")
	}
	dir := t.TempDir()
	target := filepath.Join(dir, "target.db")
	secondLink := filepath.Join(dir, "second-link.db")
	link := filepath.Join(dir, "link.db")
	require.NoError(t, os.Symlink(target, secondLink))
	require.NoError(t, os.Symlink(secondLink, link))

	require.NoError(t, TestConnection(context.Background(), zerolog.Nop(), marshalSpec(t, &Spec{ConnectionString: link})))

	for _, path := range []string{link, secondLink} {
		_, err := os.Lstat(path)
		require.NoError(t, err)
	}
	assert.NoFileExists(t, target)
}

func TestTestConnectionLeavesNoWALFilesBehind(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "new.db")
	connectionString := "file:" + path + "?_journal_mode=WAL"

	require.NoError(t, TestConnection(context.Background(), zerolog.Nop(), marshalSpec(t, &Spec{ConnectionString: connectionString})))

	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	assert.Empty(t, entries)
}

func TestTestConnectionLeavesNoFileBehindOnFailure(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "new.db")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	require.Error(t, TestConnection(ctx, zerolog.Nop(), marshalSpec(t, &Spec{ConnectionString: path})))

	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	assert.Empty(t, entries)
}

func TestDatabasePath(t *testing.T) {
	for _, tt := range []struct {
		connectionString string
		want             string
	}{
		{connectionString: "./mydb.sql", want: "./mydb.sql"},
		{connectionString: "file:./mydb.sql", want: "./mydb.sql"},
		{connectionString: "file:./mydb.sql?cache=shared&mode=rwc", want: "./mydb.sql"},
		{connectionString: ":memory:", want: ""},
		{connectionString: "file::memory:", want: ""},
		{connectionString: "file::memory:?cache=shared", want: ""},
		{connectionString: "file:/missing/db.sql?mode=memory&cache=shared", want: ""},
		{connectionString: "file:./mydb.sql?mode=ro", want: "./mydb.sql"},
		{connectionString: "file:a%20b.db", want: "a b.db"},
		{connectionString: "file:/abs/my%20dir/x.db", want: "/abs/my dir/x.db"},
		{connectionString: "file://localhost/abs/x.db", want: "/abs/x.db"},
		{connectionString: "file://example.com/abs/x.db", want: ""},
		{connectionString: "file:/abs/a%zz.db", want: "/abs/a%zz.db"},
		{connectionString: "file:/abs/a%zz.db?mode=memory", want: ""},
		{connectionString: "./mydb.sql?_busy_timeout=5000", want: "./mydb.sql"},
		{connectionString: ":memory:?cache=shared", want: ""},
	} {
		t.Run(tt.connectionString, func(t *testing.T) {
			assert.Equal(t, tt.want, databasePath(tt.connectionString))
		})
	}
}

func createDatabase(t *testing.T, path string) error {
	t.Helper()
	specBytes := marshalSpec(t, &Spec{ConnectionString: path})
	c, err := New(context.Background(), zerolog.Nop(), specBytes, plugin.NewClientOptions{})
	if err != nil {
		return err
	}
	if _, err := c.(*Client).db.Exec("CREATE TABLE IF NOT EXISTS existing (id INTEGER)"); err != nil {
		return err
	}
	return c.Close(context.Background())
}

func marshalSpec(t *testing.T, s *Spec) []byte {
	t.Helper()
	b, err := json.Marshal(s)
	require.NoError(t, err)
	return b
}
