package cmd

import (
	"context"
	"encoding/base64"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	neturl "net/url"
	"os"
	"testing"

	"github.com/cloudquery/cloudquery-api-go/auth"
	"github.com/cloudquery/cloudquery-api-go/config"
	"github.com/cloudquery/cloudquery/cli/v6/internal/platform"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func mintPlatformTestToken(t *testing.T, team string) string {
	t.Helper()
	payload := base64.RawURLEncoding.EncodeToString(
		[]byte(`{"u":"https://acme.mycloudquery.com","tm":"` + team + `"}`),
	)
	sig := base64.RawURLEncoding.EncodeToString([]byte("sig"))
	return "cqpd_" + payload + "." + sig
}

func newLoginTestCmd(t *testing.T) *cobra.Command {
	t.Helper()
	require.NoError(t, config.SetConfigHome(t.TempDir()))
	t.Cleanup(func() {
		require.NoError(t, config.UnsetConfigHome())
	})
	return newCmdLogin()
}

func TestTenantLoginURL(t *testing.T) {
	require.Equal(t,
		"https://acme.mycloudquery.com/auth/login?cliReturnTo=http%3A%2F%2Flocalhost%3A1234%2Fcallback",
		tenantLoginURL("acme.mycloudquery.com", "http://localhost:1234/callback"),
	)
	require.Equal(t,
		"http://localhost:3000/auth/login?cliReturnTo=http%3A%2F%2Flocalhost%3A1234%2Fcallback",
		tenantLoginURL("http://localhost:3000", "http://localhost:1234/callback"),
	)
}

func TestSetTeamOnPlatformLoginSetsTeamFromClaims(t *testing.T) {
	cmd := newLoginTestCmd(t)

	tokenTeam, err := platformLoginTeam(cmd, mintPlatformTestToken(t, "team-x"))
	require.NoError(t, err)
	require.NoError(t, setTeamOnPlatformLogin(cmd, tokenTeam))

	team, err := config.GetValue("team")
	require.NoError(t, err)
	require.Equal(t, "team-x", team)

	teamInternal, err := config.GetValue("team_internal")
	require.NoError(t, err)
	require.Equal(t, "false", teamInternal)
}

func TestPlatformLoginTeamRejectsMismatchedTeamFlagBeforePersisting(t *testing.T) {
	cmd := newLoginTestCmd(t)
	require.NoError(t, cmd.Flags().Set("team", "other-team"))

	_, err := platformLoginTeam(cmd, mintPlatformTestToken(t, "team-x"))
	require.ErrorContains(t, err, `belongs to team "team-x"`)

	_, err = config.GetValue("team")
	require.Error(t, err)
}

func TestSetTeamOnPlatformLoginWithoutTeamClaimClearsStaleTeam(t *testing.T) {
	cmd := newLoginTestCmd(t)
	require.NoError(t, config.SetValue("team", "team-from-a-previous-cloud-login"))

	tokenTeam, err := platformLoginTeam(cmd, mintPlatformTestToken(t, ""))
	require.NoError(t, err)
	require.NoError(t, setTeamOnPlatformLogin(cmd, tokenTeam))

	team, err := config.GetValue("team")
	require.NoError(t, err)
	require.Empty(t, team)
}

func TestNewCallbackListenerBindsLoopbackOnly(t *testing.T) {
	listener, err := newCallbackListener()
	require.NoError(t, err)
	t.Cleanup(func() { _ = listener.Close() })

	addr := listener.Addr().(*net.TCPAddr)
	require.True(t, addr.IP.Equal(net.IPv4(127, 0, 0, 1)), "listening on %s", addr)
	require.NotZero(t, addr.Port)
}

func TestCloudLoginURLCarriesCallbackStateAndCodeChallenge(t *testing.T) {
	returnTo := callbackURL(&net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 1234}, "STATE", "CHALLENGE")
	require.Equal(t, "http://127.0.0.1:1234/callback?code_challenge=CHALLENGE&state=STATE", returnTo)

	loginURL, err := neturl.Parse(cloudLoginURL("https://accounts.cloudquery.io", returnTo))
	require.NoError(t, err)
	require.Equal(t, "accounts.cloudquery.io", loginURL.Host)
	require.Equal(t, returnTo, loginURL.Query().Get("returnTo"))
}

func TestLoginCallbackRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		name          string
		host          string
		loginHost     string
		returnToParam string
		token         string
		wantLocation  string
	}{
		{
			name:          "cloud login",
			loginHost:     "accounts.cloudquery.io",
			returnToParam: "returnTo",
			token:         "firebase-refresh-token",
			wantLocation:  "https://accounts.cloudquery.io/success-close",
		},
		{
			name:          "platform login with --host",
			host:          "acme.mycloudquery.com",
			loginHost:     "acme.mycloudquery.com",
			returnToParam: "cliReturnTo",
			token:         mintPlatformTestToken(t, "acme"),
			wantLocation:  "https://acme.mycloudquery.com/success-close",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			listener, err := newCallbackListener()
			require.NoError(t, err)
			login := newLoginSession("https://accounts.cloudquery.io", "https://api.cloudquery.io", tc.host)
			var exchangedCode string
			login.exchangeCode = func(_ context.Context, _, code string) (string, error) {
				exchangedCode = code
				return tc.token, nil
			}
			var got string
			srv := httptest.NewUnstartedServer(login.handler(func(token, _ string) { got = token }))
			srv.Listener = listener
			srv.Start()
			t.Cleanup(srv.Close)

			loginPage, err := neturl.Parse(login.loginURL(listener.Addr()))
			require.NoError(t, err)
			require.Equal(t, tc.loginHost, loginPage.Host)

			callback, err := neturl.Parse(loginPage.Query().Get(tc.returnToParam))
			require.NoError(t, err)
			query := callback.Query()
			require.Equal(t, login.codeChallenge, query.Get("code_challenge"))
			query.Set("code", "ONE-TIME-CODE")
			query.Set("origin", "https://"+tc.loginHost)
			callback.RawQuery = query.Encode()

			client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
			resp, err := client.Get(callback.String())
			require.NoError(t, err)
			t.Cleanup(func() { _ = resp.Body.Close() })

			require.Equal(t, http.StatusSeeOther, resp.StatusCode)
			require.Equal(t, tc.wantLocation, resp.Header.Get("Location"))
			require.Equal(t, "ONE-TIME-CODE", exchangedCode)
			require.Equal(t, tc.token, got)
		})
	}
}

func newTestLoginSession(host string, exchangeCode func(ctx context.Context, apiBaseURL, code string) (string, error)) loginSession {
	return loginSession{
		accountsURL:   "https://accounts.cloudquery.io",
		cloudAPIURL:   "https://api.cloudquery.io",
		host:          host,
		state:         "STATE",
		codeChallenge: "CHALLENGE",
		exchangeCode:  exchangeCode,
	}
}

func exchangeReturning(token string) func(context.Context, string, string) (string, error) {
	return func(context.Context, string, string) (string, error) { return token, nil }
}

func failIfExchanged(t *testing.T) func(context.Context, string, string) (string, error) {
	return func(context.Context, string, string) (string, error) {
		t.Error("the login code must not be exchanged")
		return "", errors.New("unexpected exchange")
	}
}

func TestCallbackHandlerRejectsMissingOrWrongState(t *testing.T) {
	for _, query := range []string{
		"code=attacker-code",
		"code=attacker-code&state=",
		"code=attacker-code&state=WRONG",
		"code=attacker-code&state=STATE2",
	} {
		called := false
		h := newTestLoginSession("", failIfExchanged(t)).callbackHandler(func(string, string) { called = true })
		w := httptest.NewRecorder()
		stderr := captureStderr(t, func() {
			h(w, httptest.NewRequest(http.MethodGet, "/callback?"+query, nil))
		})

		require.Equal(t, http.StatusForbidden, w.Code, "query %q", query)
		require.Empty(t, w.Header().Get("Location"), "query %q", query)
		require.False(t, called, "query %q", query)
		require.Contains(t, stderr, "rejected a login callback with a missing or wrong state value", "query %q", query)
	}
}

func TestCallbackHandlerRejectsEmptyCode(t *testing.T) {
	for _, query := range []string{
		"state=STATE",
		"state=STATE&code=",
	} {
		called := false
		h := newTestLoginSession("", failIfExchanged(t)).callbackHandler(func(string, string) { called = true })
		w := httptest.NewRecorder()
		stderr := captureStderr(t, func() {
			h(w, httptest.NewRequest(http.MethodGet, "/callback?"+query, nil))
		})

		require.Equal(t, http.StatusBadRequest, w.Code, "query %q", query)
		require.Empty(t, w.Header().Get("Location"), "query %q", query)
		require.False(t, called, "query %q", query)
		require.Contains(t, stderr, "rejected a login callback with an empty login code", "query %q", query)
	}
}

func TestCallbackHandlerRejectsATokenInsteadOfACode(t *testing.T) {
	called := false
	h := newTestLoginSession("", failIfExchanged(t)).callbackHandler(func(string, string) { called = true })
	w := httptest.NewRecorder()
	stderr := captureStderr(t, func() {
		h(w, httptest.NewRequest(http.MethodGet, "/callback?state=STATE&token=forged-token", nil))
	})

	require.Equal(t, http.StatusBadRequest, w.Code)
	require.False(t, called)
	require.Contains(t, stderr, "rejected a login callback that carries a token instead of a one-time login code")
	require.Contains(t, stderr, "upgrade it")
}

func TestCallbackHandlerReportsTheLoginServer(t *testing.T) {
	for _, tc := range []struct {
		name   string
		host   string
		origin string
		want   string
	}{
		{name: "cloud login", want: "api.cloudquery.io"},
		{name: "--host", host: "platform.example.com", want: "platform.example.com"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var gotServer string
			h := newTestLoginSession(tc.host, exchangeReturning("firebase-refresh-token")).callbackHandler(func(_, server string) { gotServer = server })
			h(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/callback?state=STATE&code=CODE&origin="+neturl.QueryEscape(tc.origin), nil))
			require.Equal(t, tc.want, gotServer)
		})
	}
}

func TestCallbackHandlerKeepsWaitingWhenTheCodeExchangeFails(t *testing.T) {
	var got string
	attempts := 0
	login := newTestLoginSession("", func(_ context.Context, _, code string) (string, error) {
		attempts++
		if code != "REAL-CODE" {
			return "", errors.New("invalid or expired login code")
		}
		return "firebase-refresh-token", nil
	})
	h := login.callbackHandler(func(token, _ string) { got = token })

	w := httptest.NewRecorder()
	stderr := captureStderr(t, func() {
		h(w, httptest.NewRequest(http.MethodGet, "/callback?state=STATE&code=FORGED-CODE", nil))
	})
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Empty(t, got)
	require.Contains(t, stderr, "failed to exchange the login code")

	w = httptest.NewRecorder()
	h(w, httptest.NewRequest(http.MethodGet, "/callback?state=STATE&code=REAL-CODE", nil))
	require.Equal(t, http.StatusSeeOther, w.Code)
	require.Equal(t, "firebase-refresh-token", got)
	require.Equal(t, 2, attempts)
}

func TestLoginCodeExchangeBaseURL(t *testing.T) {
	for _, tc := range []struct {
		name string
		host string
		want string
	}{
		{name: "cloud login", want: "https://api.cloudquery.io"},
		{name: "--host", host: "acme.mycloudquery.com", want: "https://acme.mycloudquery.com/api"},
		{name: "--host with a scheme for local development", host: "http://localhost:3000", want: "http://localhost:3000/api"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, newTestLoginSession(tc.host, nil).exchangeBaseURL())
		})
	}
}

func TestCallbackHandlerRefusesATenantRoutedLoginWithoutHost(t *testing.T) {
	for _, origin := range []string{"https://acme.mycloudquery.com", "https://acme.cloudquery.io", "https://user:pass@acme.mycloudquery.com"} {
		called := false
		h := newTestLoginSession("", failIfExchanged(t)).callbackHandler(func(string, string) { called = true })
		w := httptest.NewRecorder()
		stderr := captureStderr(t, func() {
			h(w, httptest.NewRequest(http.MethodGet, "/callback?state=STATE&code=CODE&origin="+neturl.QueryEscape(origin), nil))
		})

		require.Equal(t, http.StatusBadRequest, w.Code, "origin %q", origin)
		require.False(t, called, "origin %q", origin)
		require.Contains(t, stderr, "cloudquery login --host acme.", "origin %q", origin)
		require.Contains(t, w.Body.String(), "cloudquery login --host acme.", "origin %q", origin)
	}
}

func TestCallbackHandlerExchangesWithTheCloudAPIForOtherOrigins(t *testing.T) {
	for _, origin := range []string{
		"",
		"https://accounts.cloudquery.io",
		"https://evil.example.com",
		"http://127.0.0.1:4040",
		"http://localhost:4040",
		"http://acme.mycloudquery.com",
	} {
		var gotBaseURL string
		h := newTestLoginSession("", func(_ context.Context, apiBaseURL, _ string) (string, error) {
			gotBaseURL = apiBaseURL
			return "firebase-refresh-token", nil
		}).callbackHandler(func(string, string) {})
		w := httptest.NewRecorder()
		h(w, httptest.NewRequest(http.MethodGet, "/callback?state=STATE&code=CODE&origin="+neturl.QueryEscape(origin), nil))

		require.Equal(t, http.StatusSeeOther, w.Code, "origin %q", origin)
		require.Equal(t, "https://api.cloudquery.io", gotBaseURL, "origin %q", origin)
	}
}

func captureStderr(t *testing.T, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	require.NoError(t, err)
	oldStderr := os.Stderr
	os.Stderr = w
	defer func() { os.Stderr = oldStderr }()

	fn()
	require.NoError(t, w.Close())
	out, err := io.ReadAll(r)
	require.NoError(t, err)
	return string(out)
}

func TestCallbackHandler(t *testing.T) {
	platformToken := mintPlatformTestToken(t, "acme")

	call := func(token, origin string) *httptest.ResponseRecorder {
		var got string
		h := newTestLoginSession("platform.example.com", exchangeReturning(token)).callbackHandler(func(t, _ string) { got = t })
		w := httptest.NewRecorder()
		h(w, httptest.NewRequest(http.MethodGet, "/callback?state=STATE&code=CODE&origin="+neturl.QueryEscape(origin), nil))
		require.Equal(t, token, got)

		return w
	}

	t.Run("platform token returns to the tenant success page", func(t *testing.T) {
		w := call(platformToken, "https://acme.cloudquery.io")

		require.Equal(t, http.StatusSeeOther, w.Code)
		require.Equal(t, "https://acme.cloudquery.io/success-close", w.Header().Get("Location"))
	})

	t.Run("platform token returns to the tenant host given with --host", func(t *testing.T) {
		w := call(platformToken, "https://platform.example.com")

		require.Equal(t, http.StatusSeeOther, w.Code)
		require.Equal(t, "https://platform.example.com/success-close", w.Header().Get("Location"))
	})

	t.Run("loopback origin is allowed for local development", func(t *testing.T) {
		w := call(platformToken, "http://localhost:4040")

		require.Equal(t, http.StatusSeeOther, w.Code)
		require.Equal(t, "http://localhost:4040/success-close", w.Header().Get("Location"))
	})

	t.Run("user info in a trusted origin is dropped from the redirect", func(t *testing.T) {
		w := call(platformToken, "https://user:pass@acme.cloudquery.io")

		require.Equal(t, http.StatusSeeOther, w.Code)
		require.Equal(t, "https://acme.cloudquery.io/success-close", w.Header().Get("Location"))
	})

	t.Run("untrusted origins fall back to plain text, never a redirect", func(t *testing.T) {
		for _, origin := range []string{
			"",
			"http://evil.example.com",
			"https://evil.example.com",
			"https://cloudquery.io.evil.example.com",
			"http://acme.cloudquery.io",
			"https://acme.cloudquery.io/path",
			"javascript:alert(1)",
			"//evil.example.com",
			"https://acme.cloudquery.io@evil.example.com",
			"https://acme.cloudquery.io:443@evil.example.com",
			"https://evil.example.com\\.cloudquery.io",
			"https://evil.example.com%2F.cloudquery.io",
			"https://evil.example.com:443.cloudquery.io",
		} {
			w := call(platformToken, origin)

			require.Equal(t, http.StatusOK, w.Code, "origin %q", origin)
			require.Empty(t, w.Header().Get("Location"), "origin %q", origin)
			require.Contains(t, w.Body.String(), "You are signed in")
		}
	})

	t.Run("cloud token still redirects to accounts", func(t *testing.T) {
		w := call("firebase-refresh-token", "https://acme.cloudquery.io")

		require.Equal(t, http.StatusSeeOther, w.Code)
		require.Equal(t, "https://accounts.cloudquery.io/success-close", w.Header().Get("Location"))
	})
}

func platformTestTokenForAPIURL(apiURL string) string {
	payload := base64.RawURLEncoding.EncodeToString([]byte(`{"u":"` + apiURL + `","tm":"acme"}`))
	return "cqpd_" + payload + "." + base64.RawURLEncoding.EncodeToString([]byte("sig"))
}

func TestCheckPlatformTokenAPIHost(t *testing.T) {
	for _, tc := range []struct {
		name     string
		apiURL   string
		flagHost string
		wantErr  bool
	}{
		{name: "trusted tenant domain", apiURL: "https://acme.mycloudquery.com"},
		{name: "trusted platform domain with api path", apiURL: "https://acme.us.platform.cloudquery.io/api"},
		{name: "host given with --host", apiURL: "https://platform.example.com", flagHost: "platform.example.com"},
		{name: "host given with --host as a URL", apiURL: "https://platform.example.com:8443", flagHost: "https://platform.example.com:8443"},
		{name: "trusted tenant domain with explicit port", apiURL: "https://acme.cloudquery.io:443"},
		{name: "host given with --host and an explicit port in the token", apiURL: "https://platform.example.com:443", flagHost: "platform.example.com"},
		{name: "--host with a trailing slash", apiURL: "https://acme.example.com", flagHost: "acme.example.com/"},
		{name: "--host as a URL with a trailing slash", apiURL: "https://acme.example.com", flagHost: "https://acme.example.com/"},
		{name: "--host match ignores case", apiURL: "https://Platform.Example.com", flagHost: "platform.example.com"},
		{name: "loopback name", apiURL: "http://localhost:3000"},
		{name: "loopback address", apiURL: "http://127.0.0.1:3000"},
		{name: "untrusted host", apiURL: "https://evil.example.com", wantErr: true},
		{name: "untrusted host that differs from --host", apiURL: "https://evil.example.com", flagHost: "platform.example.com", wantErr: true},
		{name: "lookalike of a trusted domain", apiURL: "https://cloudquery.io.evil.example.com", wantErr: true},
		{name: "user info hides the real host", apiURL: "https://acme.cloudquery.io@evil.example.com", wantErr: true},
		{name: "plain http to a trusted domain", apiURL: "http://acme.mycloudquery.com", wantErr: true},
		{name: "plain http to the --host host", apiURL: "http://platform.example.com", flagHost: "platform.example.com", wantErr: true},
		{name: "no scheme", apiURL: "acme.mycloudquery.com", wantErr: true},
		{name: "empty api url", apiURL: "", wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := checkPlatformTokenAPIHost(platformTestTokenForAPIURL(tc.apiURL), tc.flagHost)
			if tc.wantErr {
				require.ErrorContains(t, err, "refusing to save the platform token")
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestCheckPlatformTokenAPIHostRejectsMalformedToken(t *testing.T) {
	require.ErrorContains(t, checkPlatformTokenAPIHost("cqpd_not-base64.sig", ""), "refusing to save the platform token")
}

func TestSavePlatformLoginRefusesUntrustedAPIHostBeforePersisting(t *testing.T) {
	cmd := newLoginTestCmd(t)
	require.NoError(t, config.SetDataHome(t.TempDir()))
	t.Cleanup(func() { require.NoError(t, config.UnsetDataHome()) })
	require.NoError(t, auth.SaveRefreshToken("cloud-refresh-token"))

	err := savePlatformLogin(cmd, platformTestTokenForAPIURL("https://evil.example.com"), "")
	require.ErrorContains(t, err, `"evil.example.com"`)

	require.Empty(t, platform.ReadPlatformToken(), "the platform token must not be saved when it is refused")
	refreshToken, err := auth.ReadRefreshToken()
	require.NoError(t, err)
	require.Equal(t, "cloud-refresh-token", refreshToken, "the cloud refresh token must stay when the platform token is refused")
	_, err = config.GetValue("team")
	require.Error(t, err, "the team must not be saved when the token is refused")
}
