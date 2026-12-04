package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"

	"github.com/cloudquery/plugin-sdk/v4/plugin"
	"github.com/meilisearch/meilisearch-go"
	"github.com/rs/zerolog"
)

const (
	codeInvalidSpec      = "INVALID_SPEC"
	codeUnauthorized     = "UNAUTHORIZED"
	codeUnreachable      = "UNREACHABLE"
	codeConnectionFailed = "CONNECTION_FAILED"
	codeUnsupported      = "UNSUPPORTED_VERSION"
)

func TestConnection(ctx context.Context, _ zerolog.Logger, specBytes []byte) error {
	var s Spec
	if err := json.Unmarshal(specBytes, &s); err != nil {
		return plugin.NewTestConnError(codeInvalidSpec, fmt.Errorf("failed to unmarshal spec: %w", err))
	}

	s.setDefaults()
	if err := s.validate(); err != nil {
		return plugin.NewTestConnError(codeInvalidSpec, fmt.Errorf("failed to validate spec: %w", err))
	}

	mClient, err := s.getClient()
	if err != nil {
		return plugin.NewTestConnError(codeInvalidSpec, err)
	}
	defer mClient.Close()

	version, err := mClient.VersionWithContext(ctx)
	if err != nil {
		return processError(err)
	}

	if err := verifySupportedVersion(version.PkgVersion); err != nil {
		return plugin.NewTestConnError(codeUnsupported, err)
	}

	return nil
}

func processError(err error) error {
	var mErr *meilisearch.Error
	if errors.As(err, &mErr) {
		var dnsErr *net.DNSError
		if errors.As(mErr.OriginError, &dnsErr) {
			return plugin.NewTestConnError(codeUnreachable, fmt.Errorf("no such host %q", dnsErr.Name))
		}

		switch mErr.StatusCode {
		case http.StatusUnauthorized, http.StatusForbidden:
			return plugin.NewTestConnError(codeUnauthorized, err)
		case 0:
			return plugin.NewTestConnError(codeUnreachable, err)
		}
	}

	return plugin.NewTestConnError(codeConnectionFailed, err)
}
