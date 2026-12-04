package client

import (
	"context"
	"errors"
	"net/http"

	"cloud.google.com/go/auth"
	"github.com/cloudquery/plugin-sdk/v4/plugin"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"google.golang.org/api/googleapi"
)

type NewClientFn func(context.Context, zerolog.Logger, []byte, plugin.NewClientOptions) (plugin.Client, error)

const (
	codeInvalidSpec      string = "INVALID_SPEC"
	codeAuthFailed       string = "AUTH_FAILED"
	codeUnauthorized     string = "UNAUTHORIZED"
	codeBucketNotFound   string = "BUCKET_NOT_FOUND"
	codeConnectionFailed string = "CONNECTION_FAILED"
)

func NewConnectionTester(createClientFn NewClientFn) plugin.ConnectionTester {
	return func(ctx context.Context, logger zerolog.Logger, specBytes []byte) error {
		invocationID, err := uuid.NewRandom()
		if err != nil {
			return err
		}

		c, err := createClientFn(ctx, logger, specBytes, plugin.NewClientOptions{InvocationID: invocationID.String()})
		if err == nil {
			if c != nil {
				_ = c.Close(ctx)
			}
			return nil
		}

		switch {
		case errors.Is(err, errCredentials):
			return plugin.NewTestConnError(codeAuthFailed, err)
		case errors.Is(err, errTestWriteFailed):
			return plugin.NewTestConnError(bucketAccessErrorCode(err), err)
		default:
			return plugin.NewTestConnError(codeInvalidSpec, err)
		}
	}
}

func bucketAccessErrorCode(err error) string {
	var authErr *auth.Error
	if errors.As(err, &authErr) && !authErr.Temporary() {
		return codeAuthFailed
	}

	var apiErr *googleapi.Error
	if errors.As(err, &apiErr) {
		switch apiErr.Code {
		case http.StatusUnauthorized, http.StatusForbidden:
			return codeUnauthorized
		case http.StatusNotFound:
			return codeBucketNotFound
		}
	}

	return codeConnectionFailed
}
