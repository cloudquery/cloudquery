package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"testing"

	"github.com/cloudquery/plugin-sdk/v4/plugin"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConnectionTester(t *testing.T) {
	cases := []struct {
		name          string
		spec          []byte
		code          string
		clientBuilder func() (plugin.Client, error)
	}{
		{
			name:          "ok",
			spec:          []byte(`{"endpoint": "ws://localhost:8182"}`),
			clientBuilder: func() (plugin.Client, error) { return &Client{}, nil },
		},
		{
			name:          "error/invalid_spec_unmarshal",
			spec:          []byte(`{null}`),
			code:          codeInvalidSpec,
			clientBuilder: func() (plugin.Client, error) { return &Client{}, nil },
		},
		{
			name:          "error/invalid_spec_validate",
			spec:          []byte(`{"endpoint": ""}`),
			code:          codeInvalidSpec,
			clientBuilder: func() (plugin.Client, error) { return &Client{}, nil },
		},
		{
			name: "error/unreachable_dns",
			spec: []byte(`{"endpoint": "ws://localhost:8182"}`),
			code: codeUnreachable,
			clientBuilder: func() (plugin.Client, error) {
				return nil, fmt.Errorf("E0104: no successful connections could be made: %s", "dial tcp: lookup unknownhost: no such host")
			},
		},
		{
			name: "error/unreachable_connection_refused",
			spec: []byte(`{"endpoint": "ws://localhost:8182"}`),
			code: codeUnreachable,
			clientBuilder: func() (plugin.Client, error) {
				return nil, &net.OpError{Op: "dial", Err: errors.New("connect: connection refused")}
			},
		},
		{
			name: "error/unauthorized_bad_handshake",
			spec: []byte(`{"endpoint": "ws://localhost:8182"}`),
			code: codeUnauthorized,
			clientBuilder: func() (plugin.Client, error) {
				return nil, errors.New("E0104: no successful connections could be made: websocket: bad handshake")
			},
		},
		{
			name: "error/unauthorized_auth_failed",
			spec: []byte(`{"endpoint": "ws://localhost:8182"}`),
			code: codeUnauthorized,
			clientBuilder: func() (plugin.Client, error) {
				return nil, errors.New("E0503: failed to authenticate user : invalid credentials")
			},
		},
		{
			name: "error/unauthorized_status_code",
			spec: []byte(`{"endpoint": "ws://localhost:8182"}`),
			code: codeUnauthorized,
			clientBuilder: func() (plugin.Client, error) {
				return nil, errors.New("E0502: error in read loop, error message 'unauthorized'. statusCode: 401")
			},
		},
		{
			name: "error/unauthorized_aws_credentials",
			spec: []byte(`{"endpoint": "ws://localhost:8182"}`),
			code: codeUnauthorized,
			clientBuilder: func() (plugin.Client, error) {
				return nil, fmt.Errorf("%w: unable to retrieve AWS credentials: %w", errUnauthorized, assert.AnError)
			},
		},
		{
			name: "error/connection_failed",
			spec: []byte(`{"endpoint": "ws://localhost:8182"}`),
			code: codeConnectionFailed,
			clientBuilder: func() (plugin.Client, error) {
				return nil, errors.New("E0502: error in read loop, error message 'boom'. statusCode: 500")
			},
		},
	}

	for idx := range cases {
		tc := cases[idx]

		t.Run(tc.name, func(t *testing.T) {
			tester := NewConnectionTester(func(_ context.Context, _ zerolog.Logger, specBytes []byte, _ plugin.NewClientOptions) (plugin.Client, error) {
				spec := &Spec{}
				if err := json.Unmarshal(specBytes, spec); err != nil {
					return nil, fmt.Errorf("%w: failed to unmarshal gremlin spec: %w", errInvalidSpec, err)
				}
				if err := spec.Validate(); err != nil {
					return nil, fmt.Errorf("%w: %w", errInvalidSpec, err)
				}
				spec.SetDefaults()

				return tc.clientBuilder()
			})

			err := tester(context.Background(), zerolog.Nop(), tc.spec)
			if tc.code == "" {
				require.NoError(t, err)
				return
			}

			var connErr *plugin.TestConnError
			require.ErrorAs(t, err, &connErr)
			require.Equal(t, tc.code, connErr.Code)
		})
	}
}
