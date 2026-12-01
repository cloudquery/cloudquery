package cmd

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

const testLoginURL = "https://accounts.cloudquery.io/?returnTo=http%3A%2F%2F127.0.0.1%3A4040%2Fcallback%3Fcode_challenge%3DCHALLENGE%26state%3DSTATE"

func stubOpenBrowserFile(t *testing.T, open func(path string) error) {
	t.Helper()
	original := openBrowserFile
	openBrowserFile = open
	t.Cleanup(func() { openBrowserFile = original })
}

func TestOpenLoginPageKeepsTheLoginURLOutOfTheBrowserCommand(t *testing.T) {
	var openedPath string
	stubOpenBrowserFile(t, func(path string) error {
		openedPath = path
		return nil
	})

	page, err := openLoginPage(testLoginURL)
	require.NoError(t, err)
	t.Cleanup(page.remove)

	require.Equal(t, page.path, openedPath)
	require.NotContains(t, openedPath, "STATE")
	require.NotContains(t, openedPath, "CHALLENGE")

	info, err := os.Stat(page.path)
	require.NoError(t, err)
	if runtime.GOOS != "windows" {
		require.Equal(t, os.FileMode(0o600), info.Mode().Perm())
	}

	content, err := os.ReadFile(page.path)
	require.NoError(t, err)
	require.Contains(t, string(content), `http-equiv="refresh"`)
	require.Contains(t, string(content), "code_challenge%3DCHALLENGE%26state%3DSTATE")
}

func TestOpenLoginPageEscapesTheLoginURL(t *testing.T) {
	stubOpenBrowserFile(t, func(string) error { return nil })

	page, err := openLoginPage(`https://accounts.cloudquery.io/?a="><script>alert(1)</script>`)
	require.NoError(t, err)
	t.Cleanup(page.remove)

	content, err := os.ReadFile(page.path)
	require.NoError(t, err)
	require.NotContains(t, string(content), "<script>")
}

func TestLoginPageRemove(t *testing.T) {
	stubOpenBrowserFile(t, func(string) error { return nil })

	page, err := openLoginPage(testLoginURL)
	require.NoError(t, err)

	page.remove()
	page.remove()
	_, err = os.Stat(page.path)
	require.ErrorIs(t, err, os.ErrNotExist)
}

func TestOpenLoginPageRemovesThePageWhenTheBrowserFails(t *testing.T) {
	var openedPath string
	stubOpenBrowserFile(t, func(path string) error {
		openedPath = path
		return errors.New("no browser")
	})

	_, err := openLoginPage(testLoginURL)
	require.EqualError(t, err, "no browser")
	_, err = os.Stat(openedPath)
	require.ErrorIs(t, err, os.ErrNotExist)
}

func TestPrintCloudAccount(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/user" || r.Header.Get("Authorization") != "Bearer ID-TOKEN" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"8b3b9a0e-6d3c-4b8e-9f3e-2f7c1a1b2c3d","email":"user@example.com"}`))
	}))
	t.Cleanup(srv.Close)
	t.Setenv(envAPIURL, srv.URL)

	var out bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetOut(&out)
	cmd.SetErr(&out)

	printCloudAccount(t.Context(), cmd, "ID-TOKEN")
	require.Equal(t, "Logged in to CloudQuery Cloud as user@example.com.\n", out.String())

	out.Reset()
	printCloudAccount(t.Context(), cmd, "WRONG-TOKEN")
	require.True(t, strings.HasPrefix(out.String(), "warning: could not read the account"))
}
