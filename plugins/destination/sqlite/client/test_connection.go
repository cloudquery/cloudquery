package client

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/cloudquery/plugin-sdk/v4/plugin"
	"github.com/google/uuid"
	"github.com/mattn/go-sqlite3"
	"github.com/rs/zerolog"
)

const (
	codeInvalidSpec      = "INVALID_SPEC"
	codePathNotFound     = "PATH_NOT_FOUND"
	codePermissionDenied = "PERMISSION_DENIED"
	codeInvalidDatabase  = "INVALID_DATABASE"
	codeConnectionFailed = "CONNECTION_FAILED"
)

func TestConnection(ctx context.Context, _ zerolog.Logger, specBytes []byte) error {
	var s Spec
	if err := json.Unmarshal(specBytes, &s); err != nil {
		return plugin.NewTestConnError(codeInvalidSpec, fmt.Errorf("failed to unmarshal spec: %w", err))
	}
	s.SetDefaults()
	if s.ConnectionString == "" {
		return plugin.NewTestConnError(codeInvalidSpec, errors.New("connection_string is required"))
	}

	path := databasePath(s.ConnectionString)
	if path == "" {
		return testOpen(ctx, s.ConnectionString, path)
	}

	if err := checkDirectory(filepath.Dir(path)); err != nil {
		return err
	}

	_, statErr := os.Stat(path)
	createsFile := errors.Is(statErr, fs.ErrNotExist)

	if err := testOpen(ctx, s.ConnectionString, path); err != nil {
		return err
	}

	if createsFile {
		removeEmptyFile(path)
	}
	return nil
}

func testOpen(ctx context.Context, connectionString, path string) error {
	db, err := sql.Open("sqlite3", connectionString)
	if err != nil {
		return classify(err, path)
	}
	defer db.Close()

	if err := db.PingContext(ctx); err != nil {
		return classify(err, path)
	}
	return testWrite(ctx, db, path)
}

func testWrite(ctx context.Context, db *sql.DB, path string) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return classify(err, path)
	}
	defer func() { _ = tx.Rollback() }()

	table := "cq_test_connection_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err := tx.ExecContext(ctx, fmt.Sprintf("CREATE TABLE %q (id INTEGER)", table)); err != nil {
		return classify(err, path)
	}
	return nil
}

func checkDirectory(dir string) error {
	info, err := os.Stat(dir)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return plugin.NewTestConnError(codePathNotFound, fmt.Errorf("directory %q does not exist", dir))
	case errors.Is(err, fs.ErrPermission):
		return plugin.NewTestConnError(codePermissionDenied, fmt.Errorf("directory %q is not accessible", dir))
	case err != nil:
		return plugin.NewTestConnError(codeConnectionFailed, err)
	case !info.IsDir():
		return plugin.NewTestConnError(codePathNotFound, fmt.Errorf("%q is not a directory", dir))
	}
	return nil
}

func removeEmptyFile(path string) {
	if info, err := os.Stat(path); err == nil && info.Size() == 0 {
		_ = os.Remove(path)
	}
}

func classify(err error, path string) error {
	var sqliteErr sqlite3.Error
	if errors.As(err, &sqliteErr) {
		switch sqliteErr.Code {
		case sqlite3.ErrNotADB:
			return plugin.NewTestConnError(codeInvalidDatabase, err)
		case sqlite3.ErrCantOpen:
			return plugin.NewTestConnError(codePermissionDenied, fmt.Errorf("cannot open or create database file %q", path))
		case sqlite3.ErrPerm, sqlite3.ErrReadonly, sqlite3.ErrAuth:
			return plugin.NewTestConnError(codePermissionDenied, err)
		}
	}
	if errors.Is(err, fs.ErrPermission) {
		return plugin.NewTestConnError(codePermissionDenied, err)
	}
	return plugin.NewTestConnError(codeConnectionFailed, err)
}

func databasePath(connectionString string) string {
	path := strings.TrimPrefix(connectionString, "file:")
	params := ""
	if i := strings.IndexByte(path, '?'); i >= 0 {
		path, params = path[:i], path[i+1:]
	}
	if path == "" || path == ":memory:" || isInMemoryMode(params) {
		return ""
	}
	return path
}

func isInMemoryMode(params string) bool {
	values, err := url.ParseQuery(params)
	if err != nil {
		return false
	}
	return values.Get("mode") == "memory"
}
