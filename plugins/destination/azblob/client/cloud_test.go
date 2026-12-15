package client

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/cloud"
	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob"
	"github.com/cloudquery/cloudquery/plugins/destination/azblob/v4/client/spec"
	"github.com/cloudquery/plugin-sdk/v4/plugin"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"
)

func TestNewUsesSpecCloud(t *testing.T) {
	cases := []struct {
		cloud   spec.Cloud
		wantURL string
	}{
		{cloud: spec.CloudPublic, wantURL: "https://test.blob.core.windows.net"},
		{cloud: spec.CloudUSGovernment, wantURL: "https://test.blob.core.usgovcloudapi.net"},
		{cloud: spec.CloudChina, wantURL: "https://test.blob.core.chinacloudapi.cn"},
	}
	for _, tc := range cases {
		t.Run(string(tc.cloud), func(t *testing.T) {
			originalCredential, originalStorageClient := newCredential, newStorageClient
			t.Cleanup(func() { newCredential, newStorageClient = originalCredential, originalStorageClient })

			var gotCloud spec.Cloud
			newCredential = func(azureCloud spec.Cloud) (azcore.TokenCredential, error) {
				gotCloud = azureCloud
				return fakeCredential{}, nil
			}
			var gotURL string
			errStop := errors.New("stop before any network call")
			newStorageClient = func(serviceURL string, _ azcore.TokenCredential, _ *azblob.ClientOptions) (*azblob.Client, error) {
				gotURL = serviceURL
				return nil, errStop
			}

			s := fmt.Sprintf(`{"storage_account": "test", "container": "test", "path": "test", "format": "csv", "cloud": %q}`, tc.cloud)
			_, err := New(context.Background(), zerolog.Nop(), []byte(s), plugin.NewClientOptions{})

			require.ErrorIs(t, err, errStop)
			require.Equal(t, tc.cloud, gotCloud)
			require.Equal(t, tc.wantURL, gotURL)
		})
	}
}

func TestCredentialOptionsUseSpecCloud(t *testing.T) {
	require.Equal(t, cloud.Configuration{}, credentialOptions(spec.CloudPublic).Cloud)
	require.Equal(t, cloud.AzureGovernment, credentialOptions(spec.CloudUSGovernment).Cloud)
	require.Equal(t, cloud.AzureChina, credentialOptions(spec.CloudChina).Cloud)
}
