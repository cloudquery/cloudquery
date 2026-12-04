package client

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cloudquery/cloudquery/plugins/destination/file/v5/client/spec"
	"github.com/cloudquery/filetypes/v4"
	"github.com/cloudquery/plugin-sdk/v4/plugin"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConnectionTester(t *testing.T) {
	existingDir := t.TempDir()

	existingFile := filepath.Join(t.TempDir(), "not-a-dir")
	require.NoError(t, os.WriteFile(existingFile, []byte("x"), 0644))

	readOnlyDir := filepath.Join(t.TempDir(), "read-only")
	require.NoError(t, os.Mkdir(readOnlyDir, 0555))
	t.Cleanup(func() {
		_ = os.Chmod(readOnlyDir, 0755)
	})

	tests := []struct {
		name      string
		specBytes []byte
		wantCode  string
		skip      bool
	}{
		{
			name:      "should return an error for an invalid spec",
			specBytes: []byte("invalid"),
			wantCode:  "INVALID_SPEC",
		},
		{
			name:      "should return an error for an empty spec",
			specBytes: []byte("null"),
			wantCode:  "INVALID_SPEC",
		},
		{
			name:      "should return an error for a missing path",
			specBytes: marshalSpec(t, &spec.Spec{}),
			wantCode:  "INVALID_SPEC",
		},
		{
			name:      "should return an error for a path without a UUID when batching is enabled",
			specBytes: marshalSpec(t, newSpec(filepath.Join(existingDir, "{{TABLE}}.json"))),
			wantCode:  "INVALID_SPEC",
		},
		{
			name:      "should not return an error for an existing directory",
			specBytes: marshalSpec(t, newSpec(filepath.Join(existingDir, "{{TABLE}}", "{{UUID}}.json"))),
		},
		{
			name:      "should not return an error for a directory that can be created",
			specBytes: marshalSpec(t, newSpec(filepath.Join(existingDir, "nested", "dir", "{{TABLE}}", "{{UUID}}.json"))),
		},
		{
			name:      "should return an error when the directory is an existing file",
			specBytes: marshalSpec(t, newSpec(filepath.Join(existingFile, "{{TABLE}}", "{{UUID}}.json"))),
			wantCode:  "INVALID_CONFIG",
		},
		{
			name:      "should return an error when the directory cannot be written to",
			specBytes: marshalSpec(t, newSpec(filepath.Join(readOnlyDir, "{{TABLE}}", "{{UUID}}.json"))),
			wantCode:  "ACCESS_DENIED",
			skip:      isWritable(readOnlyDir),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.skip {
				t.Skip("directory permissions are not enforced for this user")
			}

			p := plugin.NewPlugin(
				"file",
				"development",
				New,
				plugin.WithConnectionTester(ConnectionTester),
			)

			err := p.TestConnection(context.Background(), zerolog.New(os.Stdout), tt.specBytes)
			if tt.wantCode == "" {
				require.NoError(t, err)
				return
			}

			require.Error(t, err)
			var target *plugin.TestConnError
			require.True(t, errors.As(err, &target))
			assert.Equal(t, tt.wantCode, target.Code)
		})
	}
}

func TestConnectionTesterCleansUp(t *testing.T) {
	dir := t.TempDir()
	s := newSpec(filepath.Join(dir, "nested", "{{TABLE}}", "{{UUID}}.json"))

	require.NoError(t, ConnectionTester(context.Background(), zerolog.New(os.Stdout), marshalSpec(t, s)))

	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	assert.Empty(t, entries)
}

func TestConnectionTesterCleansUpWhenMkdirAllFails(t *testing.T) {
	dir := t.TempDir()
	tooLong := strings.Repeat("x", 300)
	s := newSpec(filepath.Join(dir, "a", "b", tooLong, "{{TABLE}}", "{{UUID}}.json"))

	require.Error(t, ConnectionTester(context.Background(), zerolog.New(os.Stdout), marshalSpec(t, s)))

	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	assert.Empty(t, entries)
}

func TestConnectionTesterKeepsExistingDirectory(t *testing.T) {
	dir := t.TempDir()
	existing := filepath.Join(dir, connectionTestTable)
	require.NoError(t, os.Mkdir(existing, 0755))
	s := newSpec(filepath.Join(dir, "{{TABLE}}", "{{UUID}}.json"))

	require.NoError(t, ConnectionTester(context.Background(), zerolog.New(os.Stdout), marshalSpec(t, s)))

	assert.DirExists(t, existing)
}

func isWritable(dir string) bool {
	f, err := os.CreateTemp(dir, "probe-*")
	if err != nil {
		return false
	}
	_ = f.Close()
	_ = os.Remove(f.Name())
	return true
}

func newSpec(path string) *spec.Spec {
	return &spec.Spec{
		FileSpec: filetypes.FileSpec{Format: filetypes.FormatTypeJSON},
		Path:     path,
	}
}

func marshalSpec(t *testing.T, s *spec.Spec) []byte {
	t.Helper()

	b, err := json.Marshal(s)
	require.NoError(t, err)

	return b
}
