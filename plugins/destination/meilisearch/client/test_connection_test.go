package client

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/cloudquery/plugin-sdk/v4/plugin"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"
)

const testAPIKey = "test-api-key"

func proxyConfigured() bool {
	for _, k := range []string{"HTTP_PROXY", "http_proxy", "ALL_PROXY", "all_proxy"} {
		if os.Getenv(k) != "" {
			return true
		}
	}
	return false
}

func newMeilisearchServer(t *testing.T, pkgVersion string) *httptest.Server {
	t.Helper()

	mux := http.NewServeMux()
	mux.HandleFunc("/version", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Header.Get("Authorization") != "Bearer "+testAPIKey {
			w.WriteHeader(http.StatusForbidden)
			fmt.Fprint(w, `{"message":"The provided API key is invalid.","code":"invalid_api_key","type":"auth","link":"https://docs.meilisearch.com/errors#invalid_api_key"}`)
			return
		}
		fmt.Fprintf(w, `{"commitSha":"sha","commitDate":"2024-01-01T00:00:00Z","pkgVersion":%q}`, pkgVersion)
	})

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return server
}

func newProxyServer(t *testing.T) *httptest.Server {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprint(w, `<html><body>401 Unauthorized</body></html>`)
	}))
	t.Cleanup(server.Close)
	return server
}

func TestTestConnection(t *testing.T) {
	server := newMeilisearchServer(t, "1.6.0")
	oldServer := newMeilisearchServer(t, "1.0.2")
	proxy := newProxyServer(t)

	closedServer := httptest.NewServer(http.NewServeMux())
	closedServer.Close()

	cases := []struct {
		name         string
		spec         string
		code         string
		contains     string
		needsNoProxy bool
	}{
		{
			name: "success",
			spec: fmt.Sprintf(`{"host": %q, "api_key": %q}`, server.URL, testAPIKey),
		},
		{
			name: "invalid spec JSON",
			spec: `{"host"`,
			code: codeInvalidSpec,
		},
		{
			name: "missing host",
			spec: fmt.Sprintf(`{"api_key": %q}`, testAPIKey),
			code: codeInvalidSpec,
		},
		{
			name: "missing api key",
			spec: fmt.Sprintf(`{"host": %q}`, server.URL),
			code: codeInvalidSpec,
		},
		{
			name: "invalid ca_cert",
			spec: fmt.Sprintf(`{"host": %q, "api_key": %q, "ca_cert": "not a certificate"}`, server.URL, testAPIKey),
			code: codeInvalidSpec,
		},
		{
			name:     "wrong api key",
			spec:     fmt.Sprintf(`{"host": %q, "api_key": "wrong"}`, server.URL),
			code:     codeUnauthorized,
			contains: "The provided API key is invalid.",
		},
		{
			name:     "rejected without a meilisearch error body",
			spec:     fmt.Sprintf(`{"host": %q, "api_key": %q}`, proxy.URL, testAPIKey),
			code:     codeUnauthorized,
			contains: "401",
		},
		{
			name:     "unsupported version",
			spec:     fmt.Sprintf(`{"host": %q, "api_key": %q}`, oldServer.URL, testAPIKey),
			code:     codeUnsupported,
			contains: "1.0.2",
		},
		{
			name:         "unknown host",
			spec:         fmt.Sprintf(`{"host": "http://meilisearch.invalid", "api_key": %q}`, testAPIKey),
			code:         codeUnreachable,
			contains:     "no such host",
			needsNoProxy: true,
		},
		{
			name: "connection refused",
			spec: fmt.Sprintf(`{"host": %q, "api_key": %q}`, closedServer.URL, testAPIKey),
			code: codeUnreachable,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.needsNoProxy && proxyConfigured() {
				t.Skip("an HTTP proxy is configured, so the request never reaches the resolver")
			}

			err := TestConnection(context.Background(), zerolog.Nop(), []byte(tc.spec))
			if tc.code == "" {
				require.NoError(t, err)
				return
			}

			var connErr *plugin.TestConnError
			require.ErrorAs(t, err, &connErr)
			require.Equal(t, tc.code, connErr.Code)
			if tc.contains != "" {
				require.Contains(t, connErr.Error(), tc.contains)
			}
		})
	}
}
