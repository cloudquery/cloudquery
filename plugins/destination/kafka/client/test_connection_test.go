package client

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/IBM/sarama"
	"github.com/cloudquery/cloudquery/plugins/destination/kafka/v5/client/spec"
	"github.com/cloudquery/filetypes/v4"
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
			name: "broker closes the connection with sasl set",
			spec: `{"format":"json","brokers":["localhost:9092"],"sasl_username":"user","sasl_password":"wrong"}`,
			clientResult: func() (sarama.Client, error) {
				return nil, sarama.Wrap(sarama.ErrOutOfBrokers, io.ErrUnexpectedEOF)
			},
			expectedCode: codeUnreachable,
		},
		{
			name: "broker closes the connection without sasl",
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

	saslSpec := `{"format":"json","brokers":["broker-1:9092","broker-2:9092"],"sasl_username":"user","sasl_password":"pass"}`
	require.NoError(t, tester(context.Background(), zerolog.Nop(), []byte(saslSpec)))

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

func TestConnectionTesterAgainstTLSBrokerWithSASL(t *testing.T) {
	address := startTLSServer(t, writeSelfSignedCertificate(t))

	err := TestConnection(context.Background(), zerolog.Nop(), []byte(`{"format":"json","brokers":["`+address+`"],"sasl_username":"user","sasl_password":"wrong"}`))

	var connErr *plugin.TestConnError
	require.ErrorAs(t, err, &connErr)
	require.Equal(t, codeUnreachable, connErr.Code)
}

func TestConnectionTesterHonoursContextDeadline(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { listener.Close() })
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			t.Cleanup(func() { conn.Close() })
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()

	err = TestConnection(ctx, zerolog.Nop(), []byte(`{"format":"json","brokers":["`+listener.Addr().String()+`"]}`))

	require.Less(t, time.Since(start), 10*time.Second)
	var connErr *plugin.TestConnError
	require.ErrorAs(t, err, &connErr)
	require.Equal(t, codeTimeout, connErr.Code)
}

func TestConnectionAgainstRunningBroker(t *testing.T) {
	brokers := getenv("CQ_DEST_KAFKA_CONNECTION_STRING", defaultConnectionString)
	s, err := json.Marshal(&spec.Spec{
		Brokers:      strings.Split(brokers, ","),
		SASLUsername: getenv("CQ_DEST_KAFKA_SASL_USERNAME", ""),
		SASLPassword: getenv("CQ_DEST_KAFKA_SASL_PASSWORD", ""),
		FileSpec:     filetypes.FileSpec{Format: filetypes.FormatTypeJSON},
	})
	require.NoError(t, err)

	require.NoError(t, TestConnection(context.Background(), zerolog.Nop(), s))
}

const (
	metadataAPIKey         = 3
	saslHandshakeAPIKey    = 17
	apiVersionsAPIKey      = 18
	saslAuthenticateAPIKey = 36
)

func startTLSMockBroker(t *testing.T, server certificateFiles, handlers map[string]sarama.MockResponse) string {
	t.Helper()
	cert, err := tls.LoadX509KeyPair(server.certPath, server.keyPath)
	require.NoError(t, err)
	listener, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{Certificates: []tls.Certificate{cert}})
	require.NoError(t, err)
	broker := sarama.NewMockBrokerListener(t, 1, listener)
	t.Cleanup(broker.Close)
	handlers["ApiVersionsRequest"] = sarama.NewMockApiVersionsResponse(t).SetApiKeys([]sarama.ApiVersionsResponseKey{
		{ApiKey: metadataAPIKey, MinVersion: 0, MaxVersion: 6},
		{ApiKey: saslHandshakeAPIKey, MinVersion: 0, MaxVersion: 1},
		{ApiKey: apiVersionsAPIKey, MinVersion: 0, MaxVersion: 3},
		{ApiKey: saslAuthenticateAPIKey, MinVersion: 0, MaxVersion: 0},
	})
	handlers["MetadataRequest"] = sarama.NewMockMetadataResponse(t).SetBroker(broker.Addr(), broker.BrokerID())
	broker.SetHandlerByMap(handlers)
	return broker.Addr()
}

func tlsSpecWithoutClientCertificate(t *testing.T, address, caPath, saslPassword string) []byte {
	t.Helper()
	s := spec.Spec{
		FileSpec:   filetypes.FileSpec{Format: filetypes.FormatTypeJSON},
		Brokers:    []string{address},
		TlsDetails: &spec.TlsDetails{Enabled: true, CaFile: &caPath},
	}
	if saslPassword != "" {
		s.SASLUsername = "user"
		s.SASLPassword = saslPassword
	}
	b, err := json.Marshal(&s)
	require.NoError(t, err)
	return b
}

func TestConnectionTesterAgainstTLSBrokerWithoutClientCertificate(t *testing.T) {
	broker := writeSelfSignedCertificate(t)
	address := startTLSMockBroker(t, broker, map[string]sarama.MockResponse{})

	require.NoError(t, TestConnection(context.Background(), zerolog.Nop(), tlsSpecWithoutClientCertificate(t, address, broker.certPath, "")))
}

func TestConnectionTesterAgainstSASLSSLBrokerWithWrongPassword(t *testing.T) {
	broker := writeSelfSignedCertificate(t)
	address := startTLSMockBroker(t, broker, map[string]sarama.MockResponse{
		"SaslHandshakeRequest":    sarama.NewMockSaslHandshakeResponse(t).SetEnabledMechanisms([]string{sarama.SASLTypePlaintext}),
		"SaslAuthenticateRequest": sarama.NewMockSaslAuthenticateResponse(t).SetError(sarama.ErrSASLAuthenticationFailed),
	})

	err := TestConnection(context.Background(), zerolog.Nop(), tlsSpecWithoutClientCertificate(t, address, broker.certPath, "wrong"))

	var connErr *plugin.TestConnError
	require.ErrorAs(t, err, &connErr)
	require.Equal(t, codeAuthFailed, connErr.Code)
}
