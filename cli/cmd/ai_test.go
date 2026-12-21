package cmd

import (
	"bufio"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type overwriteRecorder struct {
	answer bool
	asked  []string
}

func (r *overwriteRecorder) confirm(name string) (bool, error) {
	r.asked = append(r.asked, name)
	return r.answer, nil
}

func newTestAIFileWriter(t *testing.T, recorder *overwriteRecorder) (*aiFileWriter, string) {
	t.Helper()
	parent := t.TempDir()
	workDir := filepath.Join(parent, "work")
	require.NoError(t, os.MkdirAll(filepath.Join(workDir, ".github", "workflows"), 0o755))
	root, err := os.OpenRoot(workDir)
	require.NoError(t, err)
	t.Cleanup(func() { _ = root.Close() })
	return newAIFileWriter(root, recorder.confirm), parent
}

func TestAIFileWriterRefusesNamesOutsideWorkingDirectory(t *testing.T) {
	recorder := &overwriteRecorder{}
	writer, parent := newTestAIFileWriter(t, recorder)

	names := []string{
		"../outside",
		filepath.Join(parent, "absolute"),
		".github/workflows/ci",
		"",
		".",
		"..",
		"-flag",
		".hidden",
	}
	for _, name := range names {
		written, err := writer.write(name, ".yaml", "kind: source")
		require.ErrorIs(t, err, errAIFunctionCallRefused, name)
		assert.False(t, written, name)
	}

	assert.NoFileExists(t, filepath.Join(parent, "outside.yaml"))
	assert.NoFileExists(t, filepath.Join(parent, "absolute.yaml"))
	assert.NoFileExists(t, filepath.Join(parent, "work", ".github", "workflows", "ci.yaml"))
	assert.Empty(t, recorder.asked)
}

func TestAIFileWriterCreatesNewFile(t *testing.T) {
	recorder := &overwriteRecorder{}
	writer, parent := newTestAIFileWriter(t, recorder)

	written, err := writer.write("aws_to_postgresql", ".yaml", "kind: source")
	require.NoError(t, err)
	assert.True(t, written)

	content, err := os.ReadFile(filepath.Join(parent, "work", "aws_to_postgresql.yaml"))
	require.NoError(t, err)
	assert.Equal(t, "kind: source", string(content))
	assert.Empty(t, recorder.asked)
}

func TestAIFileWriterRewritesFileItCreated(t *testing.T) {
	recorder := &overwriteRecorder{}
	writer, parent := newTestAIFileWriter(t, recorder)

	_, err := writer.write("sync", ".yaml", "first")
	require.NoError(t, err)
	written, err := writer.write("sync", ".yaml", "second")
	require.NoError(t, err)
	assert.True(t, written)

	content, err := os.ReadFile(filepath.Join(parent, "work", "sync.yaml"))
	require.NoError(t, err)
	assert.Equal(t, "second", string(content))
	assert.Empty(t, recorder.asked)
}

func TestAIFileWriterAsksBeforeOverwritingExistingFile(t *testing.T) {
	for _, accept := range []bool{false, true} {
		t.Run(map[bool]string{false: "declined", true: "accepted"}[accept], func(t *testing.T) {
			recorder := &overwriteRecorder{answer: accept}
			writer, parent := newTestAIFileWriter(t, recorder)
			existing := filepath.Join(parent, "work", "prod.yaml")
			require.NoError(t, os.WriteFile(existing, []byte("original"), 0o644))

			written, err := writer.write("prod", ".yaml", "replaced")
			require.NoError(t, err)
			assert.Equal(t, accept, written)
			assert.Equal(t, []string{"prod.yaml"}, recorder.asked)

			content, err := os.ReadFile(existing)
			require.NoError(t, err)
			assert.Equal(t, map[bool]string{false: "original", true: "replaced"}[accept], string(content))
		})
	}
}

func TestAIFileWriterRefusesSymlinks(t *testing.T) {
	recorder := &overwriteRecorder{answer: true}
	writer, parent := newTestAIFileWriter(t, recorder)
	workDir := filepath.Join(parent, "work")
	outside := filepath.Join(parent, "outside.yaml")
	inside := filepath.Join(workDir, ".github", "workflows", "ci.yml")
	require.NoError(t, os.WriteFile(outside, []byte("original"), 0o644))
	require.NoError(t, os.WriteFile(inside, []byte("original"), 0o644))
	require.NoError(t, os.Symlink(outside, filepath.Join(workDir, "out.yaml")))
	require.NoError(t, os.Symlink(filepath.Join(".github", "workflows", "ci.yml"), filepath.Join(workDir, "in.yaml")))

	require.NoError(t, os.Mkdir(filepath.Join(workDir, "dir.yaml"), 0o755))

	for _, name := range []string{"out", "in", "dir"} {
		_, err := writer.write(name, ".yaml", "replaced")
		require.ErrorIs(t, err, errAIFunctionCallRefused, name)
	}

	for _, target := range []string{outside, inside} {
		content, err := os.ReadFile(target)
		require.NoError(t, err)
		assert.Equal(t, "original", string(content))
	}
	assert.Empty(t, recorder.asked)
}

func TestRunAIFunctionCallOutputs(t *testing.T) {
	recorder := &overwriteRecorder{}
	writer, parent := newTestAIFileWriter(t, recorder)
	require.NoError(t, os.WriteFile(filepath.Join(parent, "work", "existing.sql"), []byte("original"), 0o644))

	cases := []struct {
		name         string
		functionCall string
		arguments    map[string]any
		wantOutput   string
	}{
		{
			name:         "spec file created",
			functionCall: "create_spec_file",
			arguments:    map[string]any{"filename_without_extension": "sync", "content": "kind: source"},
			wantOutput:   "Spec file created",
		},
		{
			name:         "SQL file created",
			functionCall: "create_sql_file",
			arguments:    map[string]any{"filename_without_extension": "query", "content": "select 1"},
			wantOutput:   "SQL file created",
		},
		{
			name:         "overwrite declined",
			functionCall: "create_sql_file",
			arguments:    map[string]any{"filename_without_extension": "existing", "content": "select 1"},
			wantOutput:   "The user declined to overwrite the existing file existing.sql. The file was not changed.",
		},
		{
			name:         "path outside working directory",
			functionCall: "create_spec_file",
			arguments:    map[string]any{"filename_without_extension": "../outside", "content": "kind: source"},
			wantOutput:   "The create_spec_file call was refused and nothing was changed:",
		},
		{
			name:         "non-string file name",
			functionCall: "create_spec_file",
			arguments:    map[string]any{"filename_without_extension": 42.0, "content": "kind: source"},
			wantOutput:   "The create_spec_file call was refused and nothing was changed:",
		},
		{
			name:         "missing content",
			functionCall: "create_sql_file",
			arguments:    map[string]any{"filename_without_extension": "query2"},
			wantOutput:   "The create_sql_file call was refused and nothing was changed:",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			output, err := runAIFunctionCall(context.Background(), tc.functionCall, tc.arguments, writer)
			require.NoError(t, err)
			assert.True(t, strings.HasPrefix(output, tc.wantOutput), output)
		})
	}

	assert.NoFileExists(t, filepath.Join(parent, "outside.yaml"))
	assert.NoFileExists(t, filepath.Join(parent, "work", "query2.sql"))
}

func TestRunAIFunctionCallRejectsUnsupportedFunction(t *testing.T) {
	writer, _ := newTestAIFileWriter(t, &overwriteRecorder{})
	_, err := runAIFunctionCall(context.Background(), "delete_everything", map[string]any{}, writer)
	require.ErrorContains(t, err, "unsupported function call: delete_everything")
}

func TestRunAIFunctionCallRefusesCloudqueryTestOutsideWorkingDirectory(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	writer, _ := newTestAIFileWriter(t, &overwriteRecorder{})

	for _, name := range []any{"../outside", "/absolute", "dir/name", "-flag", 42.0} {
		output, err := runAIFunctionCall(context.Background(), "cloudquery_test", map[string]any{"filename_without_extension": name}, writer)
		require.NoError(t, err)
		assert.True(t, strings.HasPrefix(output, "The cloudquery_test call was refused"), output)
	}
}

func TestConfirmAIOverwrite(t *testing.T) {
	cases := map[string]bool{
		"y\n":     true,
		"Y\n":     true,
		"yes\n":   true,
		"no\n":    false,
		"\n":      false,
		"":        false,
		"maybe\n": false,
	}
	for input, want := range cases {
		scanner := bufio.NewScanner(strings.NewReader(input))
		got, err := confirmAIOverwrite(scanner, "prod.yaml")
		require.NoError(t, err, input)
		assert.Equal(t, want, got, "%q", input)
	}
}
