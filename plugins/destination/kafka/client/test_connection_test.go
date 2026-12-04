package client

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"io"
	"net"
	"testing"

	"github.com/IBM/sarama"
	"github.com/cloudquery/plugin-sdk/v4/plugin"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const validSpec = `{"format":"json","brokers":["localhost:9092"]}`

type fakeKafkaClient struct {
	sarama.Client
	closeErr error
}

func (c *fakeKafkaClient) Close() error { return c.closeErr }

func TestConnectionTester(t *testing.T) {
	cases := []struct {
		name         string
		spec         string
		clientResult func() (sarama.Client, error)
		expectedCode string
	}{
		{
			name:         "ok",
			spec:         validSpec,
			clientResult: func() (sarama.Client, error) { return &fakeKafkaClient{}, nil },
		},
		{
			name:         "invalid json",
			spec:         `{`,
			expectedCode: codeInvalidSpec,
		},
		{
			name:         "no brokers",
			spec:         `{"format":"json","brokers":[]}`,
			expectedCode: codeInvalidSpec,
		},
		{
			name:         "missing tls files",
			spec:         `{"format":"json","brokers":["localhost:9092"],"tls_details":{"cert_file_path":"/no/such/cert.pem","key_file_path":"/no/such/key.pem","ca_file_path":"/no/such/ca.pem"}}`,
			expectedCode: codeInvalidSpec,
		},
		{
			name: "bad sasl credentials",
			spec: `{"format":"json","brokers":["localhost:9092"],"sasl_username":"user","sasl_password":"wrong"}`,
			clientResult: func() (sarama.Client, error) {
				return nil, sarama.Wrap(sarama.ErrOutOfBrokers, sarama.Wrap(sarama.ErrSASLAuthenticationFailed, errors.New("Authentication failed: Invalid username or password")))
			},
			expectedCode: codeAuthFailed,
		},
		{
			name: "unsupported sasl mechanism",
			spec: `{"format":"json","brokers":["localhost:9092"],"sasl_username":"user","sasl_password":"pass"}`,
			clientResult: func() (sarama.Client, error) {
				return nil, sarama.Wrap(sarama.ErrOutOfBrokers, sarama.Wrap(sarama.ErrUnsupportedSASLMechanism, errors.New("unsupported SASL mechanism")))
			},
			expectedCode: codeAuthFailed,
		},
		{
			name: "broker closes connection during sasl handshake",
			spec: `{"format":"json","brokers":["localhost:9092"],"sasl_username":"user","sasl_password":"wrong"}`,
			clientResult: func() (sarama.Client, error) {
				return nil, sarama.Wrap(sarama.ErrOutOfBrokers, io.ErrUnexpectedEOF)
			},
			expectedCode: codeAuthFailed,
		},
		{
			name: "unexpected eof without sasl is not an auth failure",
			spec: validSpec,
			clientResult: func() (sarama.Client, error) {
				return nil, sarama.Wrap(sarama.ErrOutOfBrokers, io.ErrUnexpectedEOF)
			},
			expectedCode: codeUnreachable,
		},
		{
			name: "unknown host",
			spec: validSpec,
			clientResult: func() (sarama.Client, error) {
				return nil, sarama.Wrap(sarama.ErrOutOfBrokers, &net.OpError{Err: &net.DNSError{Name: "no-such-broker"}})
			},
			expectedCode: codeDNSFailed,
		},
		{
			name: "connection refused",
			spec: validSpec,
			clientResult: func() (sarama.Client, error) {
				return nil, sarama.Wrap(sarama.ErrOutOfBrokers, &net.OpError{Op: "dial", Err: errors.New("connection refused")})
			},
			expectedCode: codeUnreachable,
		},
		{
			name: "untrusted broker certificate",
			spec: validSpec,
			clientResult: func() (sarama.Client, error) {
				return nil, sarama.Wrap(sarama.ErrOutOfBrokers, &tls.CertificateVerificationError{Err: x509.UnknownAuthorityError{}})
			},
			expectedCode: codeTLSFailed,
		},
		{
			name: "tls against a plaintext broker",
			spec: validSpec,
			clientResult: func() (sarama.Client, error) {
				return nil, sarama.Wrap(sarama.ErrOutOfBrokers, tls.RecordHeaderError{Msg: "first record does not look like a TLS handshake"})
			},
			expectedCode: codeTLSFailed,
		},
		{
			name: "other failures",
			spec: validSpec,
			clientResult: func() (sarama.Client, error) {
				return nil, assert.AnError
			},
			expectedCode: codeConnFailed,
		},
		{
			name: "close failure",
			spec: validSpec,
			clientResult: func() (sarama.Client, error) {
				return &fakeKafkaClient{closeErr: assert.AnError}, nil
			},
			expectedCode: codeConnFailed,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tester := NewConnectionTester(func([]string, *sarama.Config) (sarama.Client, error) {
				require.NotNil(t, tc.clientResult, "the tester should not have reached the Kafka client")
				return tc.clientResult()
			})

			err := tester(context.Background(), zerolog.Nop(), []byte(tc.spec))
			if tc.expectedCode == "" {
				require.NoError(t, err)
				return
			}

			var connErr *plugin.TestConnError
			require.ErrorAs(t, err, &connErr)
			require.Equal(t, tc.expectedCode, connErr.Code)
		})
	}
}

func TestConnectionTesterPassesSpecToKafkaClient(t *testing.T) {
	var brokers []string
	var conf *sarama.Config
	tester := NewConnectionTester(func(b []string, c *sarama.Config) (sarama.Client, error) {
		brokers, conf = b, c
		return &fakeKafkaClient{}, nil
	})

	spec := `{"format":"json","brokers":["broker-1:9092","broker-2:9092"],"sasl_username":"user","sasl_password":"pass"}`
	require.NoError(t, tester(context.Background(), zerolog.Nop(), []byte(spec)))

	require.Equal(t, []string{"broker-1:9092", "broker-2:9092"}, brokers)
	require.True(t, conf.Net.SASL.Enable)
	require.Equal(t, "user", conf.Net.SASL.User)
	require.Equal(t, "pass", conf.Net.SASL.Password)
}

func TestConnectionTesterAgainstUnreachableBroker(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	address := listener.Addr().String()
	require.NoError(t, listener.Close())

	err = TestConnection(context.Background(), zerolog.Nop(), []byte(`{"format":"json","brokers":["`+address+`"]}`))

	var connErr *plugin.TestConnError
	require.ErrorAs(t, err, &connErr)
	require.Equal(t, codeUnreachable, connErr.Code)
}
