package client

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"

	"github.com/IBM/sarama"
	"github.com/cloudquery/cloudquery/plugins/destination/kafka/v5/client/spec"
	"github.com/cloudquery/plugin-sdk/v4/plugin"
	"github.com/rs/zerolog"
)

const (
	codeInvalidSpec = "INVALID_SPEC"
	codeDNSFailed   = "DNS_FAILED"
	codeUnreachable = "UNREACHABLE"
	codeTLSFailed   = "TLS_FAILED"
	codeAuthFailed  = "AUTH_FAILED"
	codeConnFailed  = "CONN_FAILED"
)

type newKafkaClientFn func(brokers []string, conf *sarama.Config) (sarama.Client, error)

var TestConnection = NewConnectionTester(sarama.NewClient)

func NewConnectionTester(newKafkaClient newKafkaClientFn) plugin.ConnectionTester {
	return func(_ context.Context, logger zerolog.Logger, specBytes []byte) error {
		var s spec.Spec
		if err := json.Unmarshal(specBytes, &s); err != nil {
			return plugin.NewTestConnError(codeInvalidSpec, fmt.Errorf("failed to unmarshal spec: %w", err))
		}
		if err := s.Validate(); err != nil {
			return plugin.NewTestConnError(codeInvalidSpec, err)
		}
		s.SetDefaults()

		conf, err := newSaramaConfig(&s, logger)
		if err != nil {
			return plugin.NewTestConnError(codeInvalidSpec, err)
		}
		conf.Metadata.Retry.Max = 0

		kafkaClient, err := newKafkaClient(s.Brokers, conf)
		if err != nil {
			return classifyConnectionError(err, conf.Net.SASL.Enable)
		}
		if err := kafkaClient.Close(); err != nil {
			return plugin.NewTestConnError(codeConnFailed, err)
		}

		return nil
	}
}

func classifyConnectionError(err error, saslEnabled bool) error {
	if code, ok := saslErrorCode(err, saslEnabled); ok {
		return plugin.NewTestConnError(code, err)
	}

	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return plugin.NewTestConnError(codeDNSFailed, fmt.Errorf("no such host %q", dnsErr.Name))
	}

	if isTLSError(err) {
		return plugin.NewTestConnError(codeTLSFailed, err)
	}

	var opErr *net.OpError
	if errors.As(err, &opErr) || errors.Is(err, sarama.ErrOutOfBrokers) {
		return plugin.NewTestConnError(codeUnreachable, err)
	}

	return plugin.NewTestConnError(codeConnFailed, err)
}

func saslErrorCode(err error, saslEnabled bool) (string, bool) {
	// sarama drops the sentinel from its unwrap chain, so a broker error code is
	// only reachable through errors.Is, never errors.As.
	for _, authErr := range []sarama.KError{
		sarama.ErrSASLAuthenticationFailed,
		sarama.ErrIllegalSASLState,
		sarama.ErrUnsupportedSASLMechanism,
		sarama.ErrTopicAuthorizationFailed,
		sarama.ErrGroupAuthorizationFailed,
		sarama.ErrClusterAuthorizationFailed,
	} {
		if errors.Is(err, authErr) {
			return codeAuthFailed, true
		}
	}

	// A broker that rejects SASL/PLAIN credentials over the v0 handshake closes
	// the connection instead of answering with an error code.
	if saslEnabled && (errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF)) {
		return codeAuthFailed, true
	}

	return "", false
}

func isTLSError(err error) bool {
	var certErr *tls.CertificateVerificationError
	var recordErr tls.RecordHeaderError
	var unknownAuthorityErr x509.UnknownAuthorityError
	var hostnameErr x509.HostnameError
	var certInvalidErr x509.CertificateInvalidError
	return errors.As(err, &certErr) ||
		errors.As(err, &recordErr) ||
		errors.As(err, &unknownAuthorityErr) ||
		errors.As(err, &hostnameErr) ||
		errors.As(err, &certInvalidErr)
}
