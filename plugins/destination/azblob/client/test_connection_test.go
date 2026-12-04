package client

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"testing"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/cloudquery/cloudquery/plugins/destination/azblob/v4/client/spec"
	"github.com/cloudquery/plugin-sdk/v4/plugin"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"
)

const validSpec = `{"storage_account": "test", "container": "test", "path": "test", "format": "csv"}`

func responseError(statusCode int, errorCode string) error {
	return &azcore.ResponseError{
		StatusCode:  statusCode,
		ErrorCode:   errorCode,
		RawResponse: &http.Response{StatusCode: statusCode},
	}
}

func TestConnectionTester(t *testing.T) {
	cases := []struct {
		name          string
		spec          string
		expectedCode  string
		clientBuilder func() (plugin.Client, error)
	}{
		{
			name: "ok",
			spec: validSpec,
			clientBuilder: func() (plugin.Client, error) {
				return &Client{}, nil
			},
		},
		{
			name:         "invalid json",
			spec:         `{null}`,
			expectedCode: codeInvalidSpec,
			clientBuilder: func() (plugin.Client, error) {
				return &Client{}, nil
			},
		},
		{
			name:         "missing container",
			spec:         `{"storage_account": "test", "path": "test", "format": "csv"}`,
			expectedCode: codeInvalidSpec,
			clientBuilder: func() (plugin.Client, error) {
				return &Client{}, nil
			},
		},
		{
			name:         "credential failure",
			spec:         validSpec,
			expectedCode: codeAuthFailed,
			clientBuilder: func() (plugin.Client, error) {
				return nil, errors.Join(errCredentialFailed, errors.New("no credential found"))
			},
		},
		{
			name:         "unknown storage account",
			spec:         validSpec,
			expectedCode: codeDNSFailed,
			clientBuilder: func() (plugin.Client, error) {
				return nil, errors.Join(errTestWriteFailed, &net.DNSError{Name: "test.blob.core.windows.net", IsNotFound: true})
			},
		},
		{
			name:         "authentication failed",
			spec:         validSpec,
			expectedCode: codeAuthFailed,
			clientBuilder: func() (plugin.Client, error) {
				return nil, errors.Join(errTestWriteFailed, responseError(http.StatusUnauthorized, "AuthenticationFailed"))
			},
		},
		{
			name:         "permission mismatch",
			spec:         validSpec,
			expectedCode: codeUnauthorized,
			clientBuilder: func() (plugin.Client, error) {
				return nil, errors.Join(errTestWriteFailed, responseError(http.StatusForbidden, "AuthorizationPermissionMismatch"))
			},
		},
		{
			name:         "unknown container",
			spec:         validSpec,
			expectedCode: codeUnknownContainer,
			clientBuilder: func() (plugin.Client, error) {
				return nil, errors.Join(errTestWriteFailed, responseError(http.StatusNotFound, "ContainerNotFound"))
			},
		},
		{
			name:         "unmapped error code falls back to status code",
			spec:         validSpec,
			expectedCode: codeUnauthorized,
			clientBuilder: func() (plugin.Client, error) {
				return nil, errors.Join(errTestWriteFailed, responseError(http.StatusForbidden, "SomethingElse"))
			},
		},
		{
			name:         "storage client failure",
			spec:         validSpec,
			expectedCode: codeConnFailed,
			clientBuilder: func() (plugin.Client, error) {
				return nil, errors.Join(errStorageClientFailed, errors.New("bad service url"))
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tester := NewConnectionTester(func(_ context.Context, _ zerolog.Logger, specBytes []byte, _ plugin.NewClientOptions) (plugin.Client, error) {
				s := &spec.Spec{}
				if err := json.Unmarshal(specBytes, s); err != nil {
					return nil, err
				}
				if err := s.Validate(); err != nil {
					return nil, err
				}
				s.SetDefaults()

				return tc.clientBuilder()
			})

			err := tester(context.Background(), zerolog.Nop(), []byte(tc.spec))
			if tc.expectedCode == "" {
				require.NoError(t, err)
				return
			}

			var connErr *plugin.TestConnError
			require.ErrorAs(t, err, &connErr)
			require.Equal(t, tc.expectedCode, connErr.Code)
		})
	}
}
