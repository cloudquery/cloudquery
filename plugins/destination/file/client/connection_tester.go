package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/cloudquery/cloudquery/plugins/destination/file/v5/client/spec"
	"github.com/cloudquery/plugin-sdk/v4/plugin"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

const connectionTestTable = "cq_test_connection"

func ConnectionTester(_ context.Context, _ zerolog.Logger, specBytes []byte) error {
	var s spec.Spec
	if err := json.Unmarshal(specBytes, &s); err != nil {
		return plugin.NewTestConnError("INVALID_SPEC", fmt.Errorf("failed to unmarshal spec: %w", err))
	}
	if err := s.Validate(); err != nil {
		return plugin.NewTestConnError("INVALID_SPEC", err)
	}
	s.SetDefaults()

	filePath, err := s.ReplacePathVariables(connectionTestTable, uuid.NewString(), time.Now().UTC())
	if err != nil {
		return plugin.NewTestConnError("INVALID_CONFIG", err)
	}

	dir := filepath.Dir(filePath)
	existing, err := deepestExistingAncestor(dir)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(dir, 0755); err != nil {
		return pathError("failed to create directory", dir, err)
	}
	defer removeCreatedDirs(dir, existing)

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
			return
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
