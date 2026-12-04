package client

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/cloudquery/plugin-sdk/v4/plugin"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"
)

func TestConnectionTester(t *testing.T) {
	cases := []struct {
		name         string
		spec         string
		uploadStatus int
		code         string
		probeDeleted bool
	}{
		{
			name:         "ok",
			spec:         `{"bucket": "test", "path": "test", "format": "csv"}`,
			uploadStatus: http.StatusOK,
			probeDeleted: true,
		},
		{
			name:         "error/unauthenticated",
			spec:         `{"bucket": "test", "path": "test", "format": "csv"}`,
			uploadStatus: http.StatusUnauthorized,
			code:         codeUnauthorized,
		},
		{
			name:         "error/forbidden",
			spec:         `{"bucket": "test", "path": "test", "format": "csv"}`,
			uploadStatus: http.StatusForbidden,
			code:         codeUnauthorized,
		},
		{
			name:         "error/bucket not found",
			spec:         `{"bucket": "test", "path": "test", "format": "csv"}`,
			uploadStatus: http.StatusNotFound,
			code:         codeBucketNotFound,
		},
		{
			name:         "error/server error",
			spec:         `{"bucket": "test", "path": "test", "format": "csv"}`,
			uploadStatus: http.StatusInternalServerError,
			code:         codeConnectionFailed,
		},
		{
			name:         "error/spec",
			spec:         `{null}`,
			uploadStatus: http.StatusOK,
			code:         codeInvalidSpec,
		},
		{
			name:         "error/spec missing bucket",
			spec:         `{"path": "test", "format": "csv"}`,
			uploadStatus: http.StatusOK,
			code:         codeInvalidSpec,
		},
	}

	for idx := range cases {
		tc := cases[idx]

		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			var deleted bool
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodDelete {
					mu.Lock()
					deleted = true
					mu.Unlock()
					w.WriteHeader(http.StatusNoContent)
					return
				}
				if tc.uploadStatus != http.StatusOK {
					writeAPIError(w, tc.uploadStatus)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"bucket": "test", "name": "test-object"}`))
			}))
			defer server.Close()
			t.Setenv("STORAGE_EMULATOR_HOST", strings.TrimPrefix(server.URL, "http://"))

			err := NewConnectionTester(New)(context.Background(), zerolog.Nop(), []byte(tc.spec))
			requireCode(t, err, tc.code)

			mu.Lock()
			defer mu.Unlock()
			require.Equal(t, tc.probeDeleted, deleted)
		})
	}
}

func TestConnectionTesterTokenFailure(t *testing.T) {
	cases := []struct {
		name        string
		tokenStatus int
		code        string
	}{
		{
			name:        "invalid service account key",
			tokenStatus: http.StatusBadRequest,
			code:        codeAuthFailed,
		},
		{
			name:        "token endpoint unavailable",
			tokenStatus: http.StatusServiceUnavailable,
			code:        codeConnectionFailed,
		},
	}

	for idx := range cases {
		tc := cases[idx]

		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.tokenStatus)
				_, _ = w.Write([]byte(`{"error": "invalid_grant", "error_description": "Invalid grant: account not found"}`))
			}))
			defer server.Close()

			specBytes, err := json.Marshal(map[string]any{
				"bucket":                   "test",
				"path":                     "test",
				"format":                   "csv",
				"service_account_key_json": serviceAccountKeyJSON(t, server.URL),
			})
			require.NoError(t, err)

			err = NewConnectionTester(New)(context.Background(), zerolog.Nop(), specBytes)
			requireCode(t, err, tc.code)
		})
	}
}

func requireCode(t *testing.T, err error, code string) {
	t.Helper()

	if code == "" {
		require.NoError(t, err)
		return
	}

	var e *plugin.TestConnError
	require.ErrorAs(t, err, &e)
	require.Equal(t, code, e.Code)
}

func writeAPIError(w http.ResponseWriter, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = fmt.Fprintf(w, `{"error": {"code": %d, "message": "test error"}}`, status)
}

func serviceAccountKeyJSON(t *testing.T, tokenURL string) string {
	t.Helper()

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	privateKeyBytes, err := x509.MarshalPKCS8PrivateKey(key)
	require.NoError(t, err)

	privateKey := pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: privateKeyBytes,
	})

	keyJSON, err := json.Marshal(map[string]string{
		"type":         "service_account",
		"project_id":   "test-project",
		"client_email": "test@test-project.iam.gserviceaccount.com",
		"private_key":  string(privateKey),
		"token_uri":    tokenURL,
	})
	require.NoError(t, err)

	return string(keyJSON)
}
