package client

import (
	"context"
	"testing"

	"github.com/cloudquery/plugin-sdk/v4/plugin"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"
)

func TestConnectionTesterNullSpec(t *testing.T) {
	tester := NewConnectionTester(New)

	err := tester(context.Background(), zerolog.Nop(), []byte("null"))

	var connErr *plugin.TestConnError
	require.ErrorAs(t, err, &connErr)
	require.Equal(t, codeInvalidSpec, connErr.Code)
}
