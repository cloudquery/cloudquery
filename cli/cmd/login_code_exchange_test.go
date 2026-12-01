package cmd

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
)

type fakeLoginCodeServer struct {
	codeChallenge string
	code          string
	token         string
	used          atomic.Bool
}

func (f *fakeLoginCodeServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || r.URL.Path != "/api/cli-login/exchange" || r.Header.Get("Content-Type") != "application/json" {
		http.Error(w, "unexpected request", http.StatusNotFound)
		return
	}
	var body struct {
		Code         string `json:"code"`
		CodeVerifier string `json:"code_verifier"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "bad body", http.StatusBadRequest)
		return
	}
	if f.used.Swap(true) || body.Code != f.code || codeChallengeFor(body.CodeVerifier) != f.codeChallenge {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"message":"invalid or expired login code"}`))
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]string{"token": f.token})
}

func codeChallengeFor(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func TestNewLoginSessionUsesAnS256CodeChallenge(t *testing.T) {
	login := newLoginSession("https://accounts.cloudquery.io", "https://api.cloudquery.io", "")
	other := newLoginSession("https://accounts.cloudquery.io", "https://api.cloudquery.io", "")

	require.Len(t, login.codeChallenge, 43)
	require.NotEqual(t, login.codeChallenge, other.codeChallenge)
	require.NotEqual(t, login.state, other.state)
}

func TestLoginCodeExchange(t *testing.T) {
	login := newLoginSession("https://accounts.cloudquery.io", "https://api.cloudquery.io", "")
	fake := &fakeLoginCodeServer{codeChallenge: login.codeChallenge, code: "ONE-TIME-CODE", token: "firebase-refresh-token"}
	srv := httptest.NewServer(fake)
	t.Cleanup(srv.Close)

	t.Run("a wrong code gives no token", func(t *testing.T) {
		fake.used.Store(false)
		_, err := login.exchangeCode(context.Background(), srv.URL+"/api", "WRONG-CODE")
		require.ErrorContains(t, err, "invalid or expired login code")
	})

	t.Run("a code with a wrong verifier gives no token", func(t *testing.T) {
		fake.used.Store(false)
		attacker := newLoginSession("https://accounts.cloudquery.io", "https://api.cloudquery.io", "")
		_, err := attacker.exchangeCode(context.Background(), srv.URL+"/api", "ONE-TIME-CODE")
		require.ErrorContains(t, err, "invalid or expired login code")
	})

	t.Run("the code and the verifier give the token", func(t *testing.T) {
		fake.used.Store(false)
		token, err := login.exchangeCode(context.Background(), srv.URL+"/api", "ONE-TIME-CODE")
		require.NoError(t, err)
		require.Equal(t, "firebase-refresh-token", token)
	})

	t.Run("a reused code gives no token", func(t *testing.T) {
		_, err := login.exchangeCode(context.Background(), srv.URL+"/api", "ONE-TIME-CODE")
		require.ErrorContains(t, err, "invalid or expired login code")
	})
}

func TestLoginCodeExchangeRejectsAnEmptyToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"token":""}`))
	}))
	t.Cleanup(srv.Close)

	login := newLoginSession("https://accounts.cloudquery.io", srv.URL, "")
	_, err := login.exchangeCode(context.Background(), srv.URL, "CODE")
	require.ErrorContains(t, err, "empty token")
}

const pastedLoginCode = "Dx1sbqEf1bJ3n5kX9YzQhVv2c7Wm0aLpR4tGu8NoIeK"

func TestExchangePastedLoginCode(t *testing.T) {
	t.Run("an empty code is rejected before any exchange", func(t *testing.T) {
		_, err := exchangePastedLoginCode(context.Background(), newTestLoginSession("", failIfExchanged(t)), "")
		require.ErrorContains(t, err, "missing login code")
	})

	t.Run("a cloud login exchanges with the cloud API", func(t *testing.T) {
		var gotBaseURL string
		login := newTestLoginSession("", func(_ context.Context, apiBaseURL, _ string) (string, error) {
			gotBaseURL = apiBaseURL
			return "firebase-refresh-token", nil
		})
		token, err := exchangePastedLoginCode(context.Background(), login, pastedLoginCode)
		require.NoError(t, err)
		require.Equal(t, "firebase-refresh-token", token)
		require.Equal(t, "https://api.cloudquery.io", gotBaseURL)
	})

	t.Run("a failed cloud exchange hints at --host", func(t *testing.T) {
		login := newTestLoginSession("", func(context.Context, string, string) (string, error) {
			return "", errors.New("invalid or expired login code")
		})
		_, err := exchangePastedLoginCode(context.Background(), login, pastedLoginCode)
		require.ErrorContains(t, err, "cloudquery login --host")
	})

	t.Run("a pasted token from an older login page is rejected before any exchange", func(t *testing.T) {
		_, err := exchangePastedLoginCode(context.Background(), newTestLoginSession("", failIfExchanged(t)), "AMf-vBz_old-firebase-refresh-token-shown-by-an-older-login-page")
		require.ErrorContains(t, err, "not a one-time login code")
		require.ErrorContains(t, err, "upgrade it")
	})
}

func TestLoginCodeExchangeReportsANonJSONError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "upstream unavailable", http.StatusBadGateway)
	}))
	t.Cleanup(srv.Close)

	login := newLoginSession("https://accounts.cloudquery.io", srv.URL, "")
	_, err := login.exchangeCode(context.Background(), srv.URL, "CODE")
	require.EqualError(t, err, "login code exchange returned 502 Bad Gateway")
}

func TestLoginCodeExchangeHintsAnUpgradeWhenTheServerHasNoExchange(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(srv.Close)

	login := newLoginSession("https://accounts.cloudquery.io", srv.URL, "")
	_, err := login.exchangeCode(context.Background(), srv.URL+"/api", "CODE")
	require.ErrorContains(t, err, "does not support the login code exchange")
	require.ErrorContains(t, err, "upgrade it")
}
