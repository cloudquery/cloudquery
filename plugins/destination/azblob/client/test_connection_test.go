package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"testing"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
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
			name:         "no credential available",
			spec:         validSpec,
			expectedCode: codeAuthFailed,
			clientBuilder: func() (plugin.Client, error) {
				return nil, fmt.Errorf("%w: %w", errCredentialFailed, azidentity.NewCredentialUnavailableError("DefaultAzureCredential: failed to acquire a token"))
			},
		},
		{
			name:         "expired login",
			spec:         validSpec,
			expectedCode: codeAuthFailed,
			clientBuilder: func() (plugin.Client, error) {
				return nil, fmt.Errorf("%w: %w", errCredentialFailed, &azidentity.AuthenticationFailedError{})
			},
		},
		{
			name:         "login endpoint does not resolve",
			spec:         validSpec,
			expectedCode: codeDNSFailed,
			clientBuilder: func() (plugin.Client, error) {
				return nil, fmt.Errorf("%w: %w", errCredentialFailed, &net.DNSError{Name: "login.microsoftonline.com", IsNotFound: true})
			},
		},
		{
			name:         "login endpoint unreachable",
			spec:         validSpec,
			expectedCode: codeConnectionFailed,
			clientBuilder: func() (plugin.Client, error) {
				return nil, fmt.Errorf("%w: %w", errCredentialFailed, &url.Error{Op: "Post", URL: "https://login.microsoftonline.com", Err: errors.New("connection refused")})
			},
		},
		{
			name:         "unknown storage account",
			spec:         validSpec,
			expectedCode: codeDNSFailed,
			clientBuilder: func() (plugin.Client, error) {
				return nil, fmt.Errorf("%w: %w", errTestWriteFailed, &net.DNSError{Name: "test.blob.core.windows.net", IsNotFound: true})
			},
		},
		{
			name:         "authentication failed",
			spec:         validSpec,
			expectedCode: codeAuthFailed,
			clientBuilder: func() (plugin.Client, error) {
				return nil, fmt.Errorf("%w: %w", errTestWriteFailed, responseError(http.StatusUnauthorized, "AuthenticationFailed"))
			},
		},
		{
			name:         "permission mismatch",
			spec:         validSpec,
			expectedCode: codeUnauthorized,
			clientBuilder: func() (plugin.Client, error) {
				return nil, fmt.Errorf("%w: %w", errTestWriteFailed, responseError(http.StatusForbidden, "AuthorizationPermissionMismatch"))
			},
		},
		{
			name:         "unknown container",
			spec:         validSpec,
			expectedCode: codeUnknownContainer,
			clientBuilder: func() (plugin.Client, error) {
				return nil, fmt.Errorf("%w: %w", errTestWriteFailed, responseError(http.StatusNotFound, "ContainerNotFound"))
			},
		},
		{
			name:         "unmapped error code falls back to status code",
			spec:         validSpec,
			expectedCode: codeUnauthorized,
			clientBuilder: func() (plugin.Client, error) {
				return nil, fmt.Errorf("%w: %w", errTestWriteFailed, responseError(http.StatusForbidden, "SomethingElse"))
			},
		},
		{
			name:         "storage client failure",
			spec:         validSpec,
			expectedCode: codeConnectionFailed,
			clientBuilder: func() (plugin.Client, error) {
				return nil, fmt.Errorf("%w: %w", errStorageClientFailed, errors.New("bad service url"))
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

type fakeCredential struct {
	err error
}

func (f fakeCredential) GetToken(context.Context, policy.TokenRequestOptions) (azcore.AccessToken, error) {
	return azcore.AccessToken{}, f.err
}

func TestConnectionTesterCredentialErrors(t *testing.T) {
	cases := []struct {
		name         string
		err          error
		expectedCode string
	}{
		{
			name:         "no credential in the chain",
			err:          azidentity.NewCredentialUnavailableError("DefaultAzureCredential: failed to acquire a token"),
			expectedCode: codeAuthFailed,
		},
		{
			name:         "rejected credential",
			err:          &azidentity.AuthenticationFailedError{},
			expectedCode: codeAuthFailed,
		},
		{
			name:         "login endpoint does not resolve",
			err:          &net.DNSError{Name: "login.microsoftonline.com", IsNotFound: true},
			expectedCode: codeDNSFailed,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			original := newCredential
			t.Cleanup(func() { newCredential = original })
			newCredential = func() (azcore.TokenCredential, error) {
				return fakeCredential{err: tc.err}, nil
			}

			err := NewConnectionTester(New)(context.Background(), zerolog.Nop(), []byte(validSpec))

			var connErr *plugin.TestConnError
			require.ErrorAs(t, err, &connErr)
			require.Equal(t, tc.expectedCode, connErr.Code)
		})
	}
}
