package client

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"cloud.google.com/go/storage"
	"github.com/cloudquery/cloudquery/plugins/destination/gcs/v5/client/spec"
	"github.com/cloudquery/plugin-sdk/v4/plugin"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/api/googleapi"
)

func TestConnectionTester(t *testing.T) {
	cases := []struct {
		name          string
		spec          []byte
		code          string
		clientBuilder func() (plugin.Client, error)
	}{
		{
			name: "ok",
			spec: []byte(`{"bucket": "test", "path": "test", "format": "csv"}`),
			clientBuilder: func() (plugin.Client, error) {
				return &Client{}, nil
			},
		},
		{
			name: "error/credentials",
			spec: []byte(`{"bucket": "test", "path": "test", "format": "csv"}`),
			code: codeAuthFailed,
			clientBuilder: func() (plugin.Client, error) {
				return nil, errors.Join(errCredentials, assert.AnError)
			},
		},
		{
			name: "error/unauthorized",
			spec: []byte(`{"bucket": "test", "path": "test", "format": "csv"}`),
			code: codeUnauthorized,
			clientBuilder: func() (plugin.Client, error) {
				return nil, errors.Join(errTestWriteFailed, &googleapi.Error{Code: http.StatusForbidden})
			},
		},
		{
			name: "error/bucket not found",
			spec: []byte(`{"bucket": "test", "path": "test", "format": "csv"}`),
			code: codeBucketNotFound,
			clientBuilder: func() (plugin.Client, error) {
				return nil, errors.Join(errTestWriteFailed, storage.ErrBucketNotExist)
			},
		},
		{
			name: "error/bucket not found from api",
			spec: []byte(`{"bucket": "test", "path": "test", "format": "csv"}`),
			code: codeBucketNotFound,
			clientBuilder: func() (plugin.Client, error) {
				return nil, errors.Join(errTestWriteFailed, &googleapi.Error{Code: http.StatusNotFound})
			},
		},
		{
			name: "error/connection failed",
			spec: []byte(`{"bucket": "test", "path": "test", "format": "csv"}`),
			code: codeConnectionFailed,
			clientBuilder: func() (plugin.Client, error) {
				return nil, errors.Join(errTestWriteFailed, assert.AnError)
			},
		},
		{
			name: "error/spec",
			spec: []byte(`{null}`),
			code: codeInvalidSpec,
			clientBuilder: func() (plugin.Client, error) {
				return &Client{}, nil
			},
		},
		{
			name: "error/spec missing bucket",
			spec: []byte(`{"path": "test", "format": "csv"}`),
			code: codeInvalidSpec,
			clientBuilder: func() (plugin.Client, error) {
				return &Client{}, nil
			},
		},
	}

	for idx := range cases {
		tc := cases[idx]

		t.Run(tc.name, func(t *testing.T) {
			tester := NewConnectionTester(func(_ context.Context, _ zerolog.Logger, specBytes []byte, _ plugin.NewClientOptions) (plugin.Client, error) {
				s := &spec.Spec{}
				if err := json.Unmarshal(specBytes, s); err != nil {
					return nil, err
				}
				s.SetDefaults()
				if err := s.Validate(); err != nil {
					return nil, err
				}

				return tc.clientBuilder()
			})

			err := tester(context.Background(), zerolog.Nop(), tc.spec)
			if tc.code == "" {
				require.NoError(t, err)
				return
			}

			var e *plugin.TestConnError
			require.ErrorAs(t, err, &e)
			require.Equal(t, tc.code, e.Code)
		})
	}
}
