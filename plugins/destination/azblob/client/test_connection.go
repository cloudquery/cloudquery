package client

import (
	"context"
	"errors"
	"net"
	"net/http"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob/bloberror"
	"github.com/cloudquery/plugin-sdk/v4/plugin"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

type NewClientFn func(context.Context, zerolog.Logger, []byte, plugin.NewClientOptions) (plugin.Client, error)

const (
	codeInvalidSpec      string = "INVALID_SPEC"
	codeAuthFailed       string = "AUTH_FAILED"
	codeUnauthorized     string = "UNAUTHORIZED"
	codeUnknownContainer string = "UNKNOWN_CONTAINER"
	codeDNSFailed        string = "DNS_FAILED"
	codeConnectionFailed string = "CONNECTION_FAILED"
)

func NewConnectionTester(createClientFn NewClientFn) plugin.ConnectionTester {
	return func(ctx context.Context, logger zerolog.Logger, specBytes []byte) error {
		invocationID, err := uuid.NewRandom()
		if err != nil {
			return err
		}

		client, err := createClientFn(ctx, logger, specBytes, plugin.NewClientOptions{InvocationID: invocationID.String()})
		if err == nil {
			return client.Close(ctx)
		}

		switch {
		case errors.Is(err, errCredentialFailed):
			return plugin.NewTestConnError(credentialErrorCode(err), err)
		case errors.Is(err, errStorageClientFailed), errors.Is(err, errTestWriteFailed):
			return plugin.NewTestConnError(connectionErrorCode(err), err)
		default:
			return plugin.NewTestConnError(codeInvalidSpec, err)
		}
	}
}

func credentialErrorCode(err error) string {
	if code, ok := networkErrorCode(err); ok {
		return code
	}

	return codeAuthFailed
}

func networkErrorCode(err error) (string, bool) {
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return codeDNSFailed, true
	}

	var netErr net.Error
	if errors.As(err, &netErr) {
		return codeConnectionFailed, true
	}

	return "", false
}

func connectionErrorCode(err error) string {
	if code, ok := networkErrorCode(err); ok {
		return code
	}

	var authErr *azidentity.AuthenticationFailedError
	if errors.As(err, &authErr) {
		return codeAuthFailed
	}

	switch {
	case bloberror.HasCode(err, bloberror.AuthenticationFailed, bloberror.InvalidAuthenticationInfo, bloberror.NoAuthenticationInformation):
		return codeAuthFailed
	case bloberror.HasCode(err, bloberror.AuthorizationFailure, bloberror.AuthorizationPermissionMismatch, bloberror.InsufficientAccountPermissions, bloberror.AccountIsDisabled):
		return codeUnauthorized
	case bloberror.HasCode(err, bloberror.ContainerNotFound, bloberror.ResourceNotFound):
		return codeUnknownContainer
	}

	var respErr *azcore.ResponseError
	if errors.As(err, &respErr) {
		switch respErr.StatusCode {
		case http.StatusUnauthorized:
			return codeAuthFailed
		case http.StatusForbidden:
			return codeUnauthorized
		case http.StatusNotFound:
			return codeUnknownContainer
		}
	}

	return codeConnectionFailed
}
