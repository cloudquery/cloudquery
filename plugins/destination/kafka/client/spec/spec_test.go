package spec

import (
	"testing"

	"github.com/cloudquery/filetypes/v4"
	"github.com/stretchr/testify/require"
)

func TestValidateRequiresCertificateAndKeyTogether(t *testing.T) {
	path := "/path/to/file.pem"
	cases := []struct {
		name       string
		tlsDetails *TlsDetails
		expectErr  bool
	}{
		{name: "no tls details"},
		{name: "tls without client certificate", tlsDetails: &TlsDetails{Enabled: true}},
		{name: "tls with only a ca file", tlsDetails: &TlsDetails{Enabled: true, CaFile: &path}},
		{name: "mutual tls", tlsDetails: &TlsDetails{CertFile: &path, KeyFile: &path, CaFile: &path}},
		{name: "certificate without key", tlsDetails: &TlsDetails{Enabled: true, CertFile: &path}, expectErr: true},
		{name: "key without certificate", tlsDetails: &TlsDetails{Enabled: true, KeyFile: &path}, expectErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := Spec{
				FileSpec:   filetypes.FileSpec{Format: filetypes.FormatTypeJSON},
				Brokers:    []string{"localhost:9092"},
				TlsDetails: tc.tlsDetails,
			}

			err := s.Validate()

			if tc.expectErr {
				require.ErrorContains(t, err, "cert_file_path and key_file_path must be set together")
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestTlsDetailsIsEnabled(t *testing.T) {
	path := "/path/to/file.pem"
	cases := []struct {
		name       string
		tlsDetails *TlsDetails
		expected   bool
	}{
		{name: "nil"},
		{name: "empty", tlsDetails: &TlsDetails{}},
		{name: "enabled without files", tlsDetails: &TlsDetails{Enabled: true}, expected: true},
		{name: "all three files", tlsDetails: &TlsDetails{CertFile: &path, KeyFile: &path, CaFile: &path}, expected: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.expected, tc.tlsDetails.IsEnabled())
		})
	}
}
