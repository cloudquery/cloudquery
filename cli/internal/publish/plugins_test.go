package publish

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/distribution/reference"
	"github.com/moby/moby/api/pkg/authconfig"
	"github.com/moby/moby/api/types/registry"
	"github.com/stretchr/testify/require"
)

func getDockerTokenWithChallenge(t *testing.T, challenge string) error {
	t.Helper()
	ts := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("WWW-Authenticate", challenge)
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer ts.Close()

	host := strings.TrimPrefix(ts.URL, "https://")
	ref, err := reference.ParseNormalizedNamed(fmt.Sprintf("%s/test", host))
	if err != nil {
		t.Fatalf("failed to parse reference: %v", err)
	}

	_, err = getDockerToken(context.Background(), ref, "latest", "team", "user", "pass", true)
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
	return err
}

func TestGetDockerTokenTokenRequestError(t *testing.T) {
	err := getDockerTokenWithChallenge(t, "Bearer realm=\"https://auth.example.com/token#\",service=\"registry\",scope=\"repository:test:pull%zz\"")
	if !strings.Contains(err.Error(), "could not create request") {
		t.Fatalf("expected a %q error, got: %v", "could not create request", err)
	}
}

func TestGetDockerTokenInvalidRealmError(t *testing.T) {
	err := getDockerTokenWithChallenge(t, "Bearer realm=\"ftp://auth.example.com/token\",service=\"registry\",scope=\"repository:test:pull\"")
	if !strings.Contains(err.Error(), "invalid token realm") {
		t.Fatalf("expected a %q error, got: %v", "invalid token realm", err)
	}
}

func TestValidateTokenRealm(t *testing.T) {
	tests := []struct {
		name           string
		realm          string
		allowPlainHTTP bool
		wantErr        bool
	}{
		{name: "https", realm: "https://auth.example.com/token"},
		{name: "http rejected", realm: "http://auth.example.com/token", wantErr: true},
		{name: "http allowed for local registry", realm: "http://localhost:5000/token", allowPlainHTTP: true},
		{name: "other scheme rejected for local registry", realm: "ftp://localhost/token", allowPlainHTTP: true, wantErr: true},
		{name: "missing scheme", realm: "auth.example.com/token", wantErr: true},
		{name: "unparsable", realm: "://bad", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateTokenRealm(tt.realm, tt.allowPlainHTTP)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validateTokenRealm() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestIsLocalhostRegistry(t *testing.T) {
	tests := []struct {
		domain string
		want   bool
	}{
		{domain: "localhost", want: true},
		{domain: "localhost:5000", want: true},
		{domain: "localhost.example.com", want: false},
		{domain: "localhost.example.com:5000", want: false},
		{domain: "localhostx", want: false},
		{domain: "docker.cloudquery.io", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.domain, func(t *testing.T) {
			if got := isLocalhostRegistry(tt.domain); got != tt.want {
				t.Fatalf("isLocalhostRegistry(%q) = %v, want %v", tt.domain, got, tt.want)
			}
		})
	}
}

func TestGetSpecJsonScheme(t *testing.T) {
	dir := t.TempDir()

	got, err := GetSpecJsonScheme(dir)
	if err != nil {
		t.Fatalf("unexpected error for missing file: %v", err)
	}
	if got != nil {
		t.Fatalf("expected nil for missing file, got: %v", *got)
	}

	want := `{"type":"object"}`
	if err := os.WriteFile(filepath.Join(dir, "spec_json_schema.json"), []byte(want), 0o644); err != nil {
		t.Fatalf("failed to write spec_json_schema.json: %v", err)
	}

	got, err = GetSpecJsonScheme(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got == nil || *got != want {
		t.Fatalf("got %v, want %q", got, want)
	}
}

func TestPublishToDockerRegistrySendsRegistryToken(t *testing.T) {
	for name, opts := range map[string]Opts{
		"with progress":    {},
		"without progress": {NoProgress: true},
	} {
		t.Run(name, func(t *testing.T) {
			testPublishToDockerRegistrySendsRegistryToken(t, opts)
		})
	}
}

func testPublishToDockerRegistrySendsRegistryToken(t *testing.T, opts Opts) {
	t.Helper()
	var tokenRequest *http.Request
	var registryURL string
	registryServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/auth" {
			tokenRequest = r
			_, _ = w.Write([]byte(`{"token":"registry-token"}`))
			return
		}
		w.Header().Set("WWW-Authenticate", fmt.Sprintf(`Bearer realm="%s/auth",service="registry",scope="repository:team/source-test:pull,push"`, registryURL))
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer registryServer.Close()
	registryURL = strings.Replace(registryServer.URL, "127.0.0.1", "localhost", 1)

	var pushAuth *registry.AuthConfig
	dockerServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/images/load"):
			_, _ = w.Write([]byte(`{"stream":"loaded"}`))
		case strings.HasSuffix(r.URL.Path, "/push"):
			pushAuth, _ = authconfig.Decode(r.Header.Get("X-Registry-Auth"))
			_, _ = w.Write([]byte(`{"errorDetail":{"message":"stop after push"},"error":"stop after push"}`))
		default:
			w.Header().Set("Api-Version", "1.52")
		}
	}))
	defer dockerServer.Close()
	t.Setenv("DOCKER_HOST", strings.Replace(dockerServer.URL, "http://", "tcp://", 1))

	distDir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(distDir, "image.tar"), nil, 0o600))
	host := strings.TrimPrefix(registryURL, "https://")
	err := PublishToDockerRegistry(context.Background(), "api-key", distDir, PackageJSONV1{
		Team:    "team",
		Version: "v1.0.0",
		SupportedTargets: []TargetBuild{
			{OS: "linux", Arch: "amd64", Path: "image.tar", DockerImageTag: host + "/team/source-test:v1.0.0-linux-amd64"},
		},
	}, opts)

	require.ErrorContains(t, err, "stop after push")
	require.NotNil(t, tokenRequest)
	require.Equal(t, "v1.0.0", tokenRequest.Header.Get("X-Meta-Plugin-Version"))
	require.Equal(t, "team", tokenRequest.Header.Get("X-Meta-User-Team-Name"))
	require.NotNil(t, pushAuth)
	require.Equal(t, "registry-token", pushAuth.RegistryToken)
	require.Equal(t, host, pushAuth.ServerAddress)
}

func TestGetDockerTokenIncludesResponseBodyInError(t *testing.T) {
	var ts *httptest.Server
	ts = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/auth" {
			w.WriteHeader(http.StatusUnprocessableEntity)
			_, _ = w.Write([]byte(`{"details":"Overwriting a non-draft plugin version is not allowed"}`))
			return
		}
		w.Header().Set("WWW-Authenticate", fmt.Sprintf(`Bearer realm="%s/auth",service="registry",scope="repository:team/source-test:pull,push"`, ts.URL))
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer ts.Close()

	ref, err := reference.ParseNormalizedNamed(strings.TrimPrefix(ts.URL, "https://") + "/team/source-test")
	require.NoError(t, err)

	_, err = getDockerToken(context.Background(), ref, "v1.0.0", "team", "cli", "api-key", true)
	require.ErrorContains(t, err, "422")
	require.ErrorContains(t, err, "Overwriting a non-draft plugin version is not allowed")
}
