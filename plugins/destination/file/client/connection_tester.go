package client

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/cloudquery/plugin-sdk/v4/plugin"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

const connectionTestTable = "cq_test_connection"

func ConnectionTester(ctx context.Context, logger zerolog.Logger, specBytes []byte) error {
	pluginClient, err := New(ctx, logger, specBytes, plugin.NewClientOptions{NoConnection: true})
	if err != nil {
		return plugin.NewTestConnError("INVALID_SPEC", err)
	}
	defer func() {
		_ = pluginClient.Close(ctx)
	}()

	c, ok := pluginClient.(*Client)
	if !ok || c.spec == nil {
		return plugin.NewTestConnError("INVALID_SPEC", errors.New("`path` must be set"))
	}

	filePath, err := c.spec.ReplacePathVariables(connectionTestTable, uuid.NewString(), time.Now().UTC())
	if err != nil {
		return plugin.NewTestConnError("INVALID_CONFIG", err)
	}

	dir := filepath.Dir(filePath)
	existing, err := deepestExistingAncestor(dir)
	if err != nil {
		return err
	}
	defer removeCreatedDirs(dir, existing)

	if err := os.MkdirAll(dir, 0755); err != nil {
		return pathError("failed to create directory", dir, err)
	}

	return checkWritable(dir)
}

func deepestExistingAncestor(dir string) (string, error) {
	for current := dir; ; {
		info, err := os.Stat(current)
		switch {
		case err == nil && !info.IsDir():
			return "", plugin.NewTestConnError("INVALID_CONFIG", fmt.Errorf("path %q exists and is not a directory", current))
		case err == nil:
			return current, nil
		case errors.Is(err, fs.ErrPermission):
			return "", pathError("failed to access directory", current, err)
		}

		parent := filepath.Dir(current)
		if parent == current {
			return current, nil
		}
		current = parent
	}
}

func removeCreatedDirs(dir, existing string) {
	for current := dir; current != existing; {
		if err := os.Remove(current); err != nil {
			if _, statErr := os.Lstat(current); statErr == nil {
				return
			}
		}
		parent := filepath.Dir(current)
		if parent == current {
			return
		}
		current = parent
	}
}

func checkWritable(dir string) error {
	f, err := os.CreateTemp(dir, ".cq-test-connection-*")
	if err != nil {
		return pathError("failed to write to directory", dir, err)
	}
	name := f.Name()
	closeErr := f.Close()
	removeErr := os.Remove(name)
	if err := errors.Join(closeErr, removeErr); err != nil {
		return pathError("failed to write to directory", dir, err)
	}
	return nil
}

func pathError(msg, dir string, err error) error {
	code := "WRITE_FAILED"
	if errors.Is(err, fs.ErrPermission) {
		code = "ACCESS_DENIED"
	}
	return plugin.NewTestConnError(code, fmt.Errorf("%s %q: %w", msg, dir, err))
}
