package spec

import (
	"fmt"
	"testing"
	"time"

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
			Want: Spec{Path: "test/path", FileSpec: filetypes.FileSpec{Format: "json"}, BatchSize: int64Ptr(10000), BatchSizeBytes: int64Ptr(50 * 1024 * 1024), BatchTimeout: &dur30},
		},
		{
			Give: Spec{Path: "test/path", FileSpec: filetypes.FileSpec{Format: "json"}, NoRotate: true},
			Want: Spec{Path: "test/path", FileSpec: filetypes.FileSpec{Format: "json"}, NoRotate: true, BatchSize: int64Ptr(0), BatchSizeBytes: int64Ptr(0), BatchTimeout: &dur0},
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
		Name     string
		Endpoint string
		Want     string
	}{
		{Name: "default public cloud", Want: "https://cqazblobtests.blob.core.windows.net"},
		{Name: "sovereign cloud", Endpoint: "https://cqazblobtests.blob.core.usgovcloudapi.net", Want: "https://cqazblobtests.blob.core.usgovcloudapi.net"},
		{Name: "private endpoint", Endpoint: "https://blob.storage.internal.example", Want: "https://blob.storage.internal.example"},
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			s := Spec{StorageAccount: storageAccount, Endpoint: tc.Endpoint}
			require.Equal(t, tc.Want, s.ServiceURL())
		})
	}
}

func TestSpec_ValidateEndpoint(t *testing.T) {
	cases := []struct {
		Endpoint string
		WantErr  bool
	}{
		{Endpoint: ""},
		{Endpoint: "https://cqazblobtests.blob.core.chinacloudapi.cn"},
		{Endpoint: "https://127.0.0.1:10000/devstoreaccount1"},
		{Endpoint: "http://127.0.0.1:10000/devstoreaccount1", WantErr: true},
		{Endpoint: "cqazblobtests.blob.core.windows.net", WantErr: true},
		{Endpoint: "ftp://cqazblobtests.blob.core.windows.net", WantErr: true},
		{Endpoint: "https://", WantErr: true},
		{Endpoint: "https://cqazblobtests.blob.core.windows.net?sv=x", WantErr: true},
		{Endpoint: "://bad", WantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.Endpoint, func(t *testing.T) {
			s := Spec{Path: "test/path", FileSpec: filetypes.FileSpec{Format: "json"}, StorageAccount: storageAccount, Container: container, Endpoint: tc.Endpoint}
			err := s.Validate()
			if tc.WantErr {
				require.ErrorContains(t, err, "`endpoint`")
			} else {
				require.NoError(t, err)
			}
		})
	}
}
