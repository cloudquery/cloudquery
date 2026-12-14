package spec

import (
	"fmt"
	"testing"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/cloud"
	"github.com/cloudquery/filetypes/v4"
	"github.com/cloudquery/plugin-sdk/v4/configtype"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/stretchr/testify/require"
)

const (
	storageAccount = "cqazblobtests"
	container      = "test"
)

func TestSpec_SetDefaults(t *testing.T) {
	dur0, dur30 := configtype.NewDuration(0), configtype.NewDuration(30*time.Second)

	cases := []struct {
		Give Spec
		Want Spec
	}{

		{
			Give: Spec{Path: "test/path", FileSpec: filetypes.FileSpec{Format: "json"}},
			Want: Spec{Path: "test/path", FileSpec: filetypes.FileSpec{Format: "json"}, Cloud: CloudPublic, BatchSize: int64Ptr(10000), BatchSizeBytes: int64Ptr(50 * 1024 * 1024), BatchTimeout: &dur30},
		},
		{
			Give: Spec{Path: "test/path", FileSpec: filetypes.FileSpec{Format: "json"}, NoRotate: true},
			Want: Spec{Path: "test/path", FileSpec: filetypes.FileSpec{Format: "json"}, NoRotate: true, Cloud: CloudPublic, BatchSize: int64Ptr(0), BatchSizeBytes: int64Ptr(0), BatchTimeout: &dur0},
		},
	}
	for _, tc := range cases {
		got := tc.Give
		got.SetDefaults()
		if diff := cmp.Diff(tc.Want, got, cmpopts.IgnoreUnexported(filetypes.FileSpec{}, configtype.Duration{})); diff != "" {
			t.Errorf("SetDefaults() mismatch (-want +got):\n%s", diff)
		}
		require.Equal(t, tc.Want.BatchTimeout, got.BatchTimeout)
	}
}

func TestSpec_Validate(t *testing.T) {
	zero, one, dur0 := int64(0), int64(1), configtype.NewDuration(0)
	cases := []struct {
		Give    Spec
		WantErr bool
	}{
		{Give: Spec{Path: "test/path", FileSpec: filetypes.FileSpec{Format: "json"}, StorageAccount: storageAccount, Container: container, BatchSize: &zero, BatchSizeBytes: &zero}, WantErr: false},
		{Give: Spec{Path: "test/path", FileSpec: filetypes.FileSpec{Format: "json"}, Container: container, BatchSize: &zero, BatchSizeBytes: &zero}, WantErr: true}, // no StorageAccount
		{Give: Spec{Path: "test/path", FileSpec: filetypes.FileSpec{Format: "json"}, NoRotate: false, StorageAccount: storageAccount, Container: container, BatchSize: &zero, BatchSizeBytes: &zero, BatchTimeout: &dur0}, WantErr: false},
		{Give: Spec{Path: "test/path", FileSpec: filetypes.FileSpec{Format: "json"}, NoRotate: true, StorageAccount: storageAccount, Container: container, BatchSize: &zero, BatchSizeBytes: &zero, BatchTimeout: &dur0}, WantErr: false},
		{Give: Spec{Path: "test/path", FileSpec: filetypes.FileSpec{Format: "json"}, NoRotate: true, StorageAccount: storageAccount, Container: container, BatchSize: &one, BatchSizeBytes: &zero, BatchTimeout: &dur0}, WantErr: true},
	}
	for i, tc := range cases {
		tc := tc
		t.Run(fmt.Sprintf("Case %d", i+1), func(t *testing.T) {
			err := tc.Give.Validate()
			if tc.WantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func int64Ptr(i int64) *int64 {
	return &i
}

func TestSpec_BlobName(t *testing.T) {
	cases := []struct {
		Table string
		Want  string
		Err   bool
	}{
		{Table: "test_table", Want: "cq/data/test_table.json"},
		{Table: "test.table", Want: "cq/data/test.table.json"},
		{Table: "../x", Err: true},
		{Table: "../../other-team/reports", Err: true},
		{Table: "..", Err: true},
		{Table: ".", Err: true},
		{Table: "", Err: true},
		{Table: "a/b", Err: true},
		{Table: `a\b`, Err: true},
		{Table: "a\x00b", Err: true},
	}
	for _, tc := range cases {
		s := &Spec{Path: "cq/data", FileSpec: filetypes.FileSpec{Format: filetypes.FormatTypeJSON}}
		got, err := s.BlobName(tc.Table)
		if tc.Err {
			require.Error(t, err, "table %q", tc.Table)
			require.Empty(t, got)
			continue
		}
		require.NoError(t, err, "table %q", tc.Table)
		require.Equal(t, tc.Want, got)
	}
}

func TestSpec_ServiceURL(t *testing.T) {
	cases := []struct {
		Cloud Cloud
		Want  string
	}{
		{Cloud: "", Want: "https://cqazblobtests.blob.core.windows.net"},
		{Cloud: CloudPublic, Want: "https://cqazblobtests.blob.core.windows.net"},
		{Cloud: CloudUSGovernment, Want: "https://cqazblobtests.blob.core.usgovcloudapi.net"},
		{Cloud: CloudChina, Want: "https://cqazblobtests.blob.core.chinacloudapi.cn"},
	}
	for _, tc := range cases {
		t.Run(string(tc.Cloud), func(t *testing.T) {
			s := Spec{StorageAccount: storageAccount, Cloud: tc.Cloud}
			require.Equal(t, tc.Want, s.ServiceURL())
		})
	}
}

func TestCloud_Configuration(t *testing.T) {
	require.Equal(t, cloud.Configuration{}, Cloud("").Configuration())
	require.Equal(t, cloud.Configuration{}, CloudPublic.Configuration())
	require.Equal(t, cloud.AzureGovernment, CloudUSGovernment.Configuration())
	require.Equal(t, cloud.AzureChina, CloudChina.Configuration())
}

func TestSpec_ValidateCloud(t *testing.T) {
	cases := []struct {
		Cloud   Cloud
		WantErr bool
	}{
		{Cloud: ""},
		{Cloud: CloudPublic},
		{Cloud: CloudUSGovernment},
		{Cloud: CloudChina},
		{Cloud: "germany", WantErr: true},
		{Cloud: "https://attacker.example", WantErr: true},
	}
	for _, tc := range cases {
		t.Run(string(tc.Cloud), func(t *testing.T) {
			s := Spec{Path: "test/path", FileSpec: filetypes.FileSpec{Format: "json"}, StorageAccount: storageAccount, Container: container, Cloud: tc.Cloud}
			err := s.Validate()
			if tc.WantErr {
				require.ErrorContains(t, err, "`cloud`")
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestSpec_ValidateStorageAccount(t *testing.T) {
	cases := []struct {
		StorageAccount string
		WantErr        bool
	}{
		{StorageAccount: "cqazblobtests"},
		{StorageAccount: "abc"},
		{StorageAccount: "abcdefghijklmnopqrstuvwx"},
		{StorageAccount: "ab", WantErr: true},
		{StorageAccount: "abcdefghijklmnopqrstuvwxy", WantErr: true},
		{StorageAccount: "CQAzBlob"},
		{StorageAccount: "cq-azblob", WantErr: true},
		{StorageAccount: "internal-host/x#", WantErr: true},
		{StorageAccount: "evil.example", WantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.StorageAccount, func(t *testing.T) {
			s := Spec{Path: "test/path", FileSpec: filetypes.FileSpec{Format: "json"}, StorageAccount: tc.StorageAccount, Container: container}
			err := s.Validate()
			if tc.WantErr {
				require.ErrorContains(t, err, "`storage_account`")
			} else {
				require.NoError(t, err)
			}
		})
	}
}
