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
	path = resolveSymlink(path)

	if err := checkDirectory(filepath.Dir(path)); err != nil {
		return err
	}

	if !createsDatabase(s.ConnectionString) && !fileExists(path) {
		return plugin.NewTestConnError(codePathNotFound, fmt.Errorf("database file %q does not exist", path))
	}

	defer removeFiles(missingFiles(databaseFiles(path)))

	return testOpen(ctx, s.ConnectionString, path)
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

func resolveSymlink(path string) string {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return resolved
	}
	target, err := os.Readlink(path)
	if err != nil {
		return path
	}
	if filepath.IsAbs(target) {
		return target
	}
	return filepath.Join(filepath.Dir(path), target)
}

func databaseFiles(path string) []string {
	return []string{path, path + "-wal", path + "-shm", path + "-journal"}
}

func missingFiles(paths []string) []string {
	var missing []string
	for _, path := range paths {
		if _, err := os.Lstat(path); errors.Is(err, fs.ErrNotExist) {
			missing = append(missing, path)
		}
	}
	return missing
}

func removeFiles(paths []string) {
	for _, path := range paths {
		if info, err := os.Lstat(path); err == nil && info.Mode().IsRegular() {
			_ = os.Remove(path)
		}
	}
}

func fileExists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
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

func createsDatabase(connectionString string) bool {
	switch connectionMode(connectionString) {
	case "ro", "rw":
		return false
	default:
		return true
	}
}

func connectionMode(connectionString string) string {
	if !strings.HasPrefix(connectionString, "file:") {
		return ""
	}
	u, err := url.Parse(connectionString)
	if err != nil {
		return ""
	}
	return u.Query().Get("mode")
}

func databasePath(connectionString string) string {
	if !strings.HasPrefix(connectionString, "file:") {
		if connectionString == ":memory:" {
			return ""
		}
		return connectionString
	}

	u, err := url.Parse(connectionString)
	if err != nil {
		return ""
	}
	if u.Host != "" && !strings.EqualFold(u.Host, "localhost") {
		return ""
	}

	path := u.Path
	if u.Opaque != "" {
		path, err = url.PathUnescape(u.Opaque)
		if err != nil {
			return ""
		}
	}
	if path == "" || path == ":memory:" || u.Query().Get("mode") == "memory" {
		return ""
	}
	return path
}
