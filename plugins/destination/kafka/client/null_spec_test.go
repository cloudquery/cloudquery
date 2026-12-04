package client

import (
	"context"
	"testing"

	"github.com/cloudquery/plugin-sdk/v4/plugin"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"
)

func TestNewNullSpec(t *testing.T) {
	_, err := New(context.Background(), zerolog.Nop(), []byte("null"), plugin.NewClientOptions{})

	require.Error(t, err)
}
