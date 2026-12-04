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
	"time"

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
	codeTimeout     = "TIMEOUT"
	codeConnFailed  = "CONN_FAILED"
)

type newKafkaClientFn func(brokers []string, conf *sarama.Config) (sarama.Client, error)

var TestConnection = NewConnectionTester(sarama.NewClient)

func NewConnectionTester(newKafkaClient newKafkaClientFn) plugin.ConnectionTester {
	return func(ctx context.Context, logger zerolog.Logger, specBytes []byte) error {
		var s spec.Spec
		if err := json.Unmarshal(specBytes, &s); err != nil {
			return plugin.NewTestConnError(codeInvalidSpec, fmt.Errorf("failed to unmarshal spec: %w", err))
		}
		if err := s.Validate(); err != nil {
			return plugin.NewTestConnError(codeInvalidSpec, err)
		}
		s.SetDefaults()

		if s.Verbose {
			sarama.Logger = NewSaramaLoggerAdapter(logger)
		}

		conf, err := newSaramaConfig(&s, logger)
		if err != nil {
			return plugin.NewTestConnError(codeInvalidSpec, err)
		}
		conf.Metadata.Retry.Max = 0
		applyDeadline(ctx, conf)

		kafkaClient, err := dialKafka(ctx, newKafkaClient, s.Brokers, conf)
		if err != nil {
			return classifyConnectionError(err)
		}
		if err := kafkaClient.Close(); err != nil {
			return plugin.NewTestConnError(codeConnFailed, err)
		}

		return nil
	}
}

func applyDeadline(ctx context.Context, conf *sarama.Config) {
	deadline, ok := ctx.Deadline()
	if !ok {
		return
	}
	remaining := time.Until(deadline)
	if remaining <= 0 {
		remaining = time.Millisecond
	}
	conf.Net.DialTimeout = min(conf.Net.DialTimeout, remaining)
	conf.Net.ReadTimeout = min(conf.Net.ReadTimeout, remaining)
	conf.Net.WriteTimeout = min(conf.Net.WriteTimeout, remaining)
}

func dialKafka(ctx context.Context, newKafkaClient newKafkaClientFn, brokers []string, conf *sarama.Config) (sarama.Client, error) {
	type dialResult struct {
		client sarama.Client
		err    error
	}
	results := make(chan dialResult, 1)
	go func() {
		client, err := newKafkaClient(brokers, conf)
		results <- dialResult{client: client, err: err}
	}()

	select {
	case result := <-results:
		return result.client, result.err
	case <-ctx.Done():
		go func() {
			if result := <-results; result.client != nil {
				_ = result.client.Close()
			}
		}()
		return nil, ctx.Err()
	}
}

func classifyConnectionError(err error) error {
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return plugin.NewTestConnError(codeTimeout, fmt.Errorf("stopped while connecting to the Kafka brokers: %w", err))
	}

	if saslErrorCode(err) {
		return plugin.NewTestConnError(codeAuthFailed, err)
	}

	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return plugin.NewTestConnError(codeDNSFailed, fmt.Errorf("failed to resolve broker host %q: %w", dnsErr.Name, err))
	}

	if isTLSError(err) {
		return plugin.NewTestConnError(codeTLSFailed, err)
	}

	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return plugin.NewTestConnError(codeUnreachable, fmt.Errorf("the broker closed the connection, check whether it expects TLS or SASL: %w", err))
	}

	var opErr *net.OpError
	if errors.As(err, &opErr) || errors.Is(err, sarama.ErrOutOfBrokers) {
		return plugin.NewTestConnError(codeUnreachable, err)
	}

	return plugin.NewTestConnError(codeConnFailed, err)
}

func saslErrorCode(err error) bool {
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
			return true
		}
	}

	return false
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
