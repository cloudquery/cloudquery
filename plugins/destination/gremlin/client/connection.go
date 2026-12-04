package client

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"

	gremlingo "github.com/apache/tinkerpop/gremlin-go/v3/driver"
	"github.com/cloudquery/plugin-sdk/v4/plugin"
	"github.com/rs/zerolog"
)

type NewClientFunc func(context.Context, zerolog.Logger, []byte, plugin.NewClientOptions) (plugin.Client, error)

const (
	codeInvalidSpec      = "INVALID_SPEC"
	codeUnreachable      = "UNREACHABLE"
	codeUnauthorized     = "UNAUTHORIZED"
	codeConnectionFailed = "CONNECTION_FAILED"
)

var (
	errInvalidSpec  = errors.New("invalid spec")
	errUnauthorized = errors.New("unauthorized")
)

func NewConnectionTester(createClientFunc NewClientFunc) plugin.ConnectionTester {
	return func(ctx context.Context, logger zerolog.Logger, specBytes []byte) error {
		cl, err := createClientFunc(ctx, logger, specBytes, plugin.NewClientOptions{})
		if err != nil {
			return testConnError(err)
		}
		defer func() { _ = cl.Close(ctx) }()

		c, ok := cl.(*Client)
		if !ok {
			return plugin.NewTestConnError(codeConnectionFailed, fmt.Errorf("unexpected client type %T", cl))
		}
		if err := c.verifyConnectivity(ctx); err != nil {
			return testConnError(err)
		}

		return nil
	}
}

func (c *Client) verifyConnectivity(ctx context.Context) error {
	if c.client == nil {
		return nil
	}

	result := make(chan error, 1)
	go func() {
		_, err := gremlingo.Traversal_().With(c.client).V().Limit(0).Count().Next()
		result <- err
	}()

	select {
	case err := <-result:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func testConnError(err error) error {
	switch {
	case errors.Is(err, errInvalidSpec):
		return plugin.NewTestConnError(codeInvalidSpec, err)
	case isUnauthorized(err):
		return plugin.NewTestConnError(codeUnauthorized, err)
	case isUnreachable(err):
		return plugin.NewTestConnError(codeUnreachable, err)
	}

	return plugin.NewTestConnError(codeConnectionFailed, err)
}

var (
	statusCodePattern       = regexp.MustCompile(`statusCode: (\d+)`)
	unauthorizedStatusCodes = []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusProxyAuthRequired, gremlinAuthenticationFailed}
	unauthorizedMessages    = []string{gremlinAuthErrorCode, badHandshakeMessage, "unable to retrieve AWS credentials", "unable to load AWS SDK config"}
	unreachableMessages     = []string{"no such host", "connection refused", "network is unreachable", "no route to host", "i/o timeout", gremlinConnectionPoolErrorCode}
)

const (
	// gremlinAuthenticationFailed is the Gremlin server status code for a failed authentication, equivalent to HTTP 403.
	gremlinAuthenticationFailed = 151
	gremlinAuthErrorCode        = "E0503"
	// badHandshakeMessage is what the websocket transport reports when the server rejects the upgrade request,
	// which is how AWS Neptune reports a failed IAM authentication.
	badHandshakeMessage            = "websocket: bad handshake"
	gremlinConnectionPoolErrorCode = "E0104"
)

func isUnauthorized(err error) bool {
	if errors.Is(err, errUnauthorized) {
		return true
	}

	msg := err.Error()
	if containsAny(msg, unauthorizedMessages) {
		return true
	}

	match := statusCodePattern.FindStringSubmatch(msg)
	if match == nil {
		return false
	}
	statusCode, convErr := strconv.Atoi(match[1])
	return convErr == nil && slices.Contains(unauthorizedStatusCodes, statusCode)
}

func isUnreachable(err error) bool {
	var (
		dnsErr *net.DNSError
		opErr  *net.OpError
	)
	if errors.As(err, &dnsErr) || errors.As(err, &opErr) || errors.Is(err, context.DeadlineExceeded) || os.IsTimeout(err) {
		return true
	}

	return containsAny(err.Error(), unreachableMessages)
}

func containsAny(msg string, needles []string) bool {
	return slices.ContainsFunc(needles, func(needle string) bool {
		return strings.Contains(msg, needle)
	})
}
