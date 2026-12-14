package client

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/IBM/sarama"
	"github.com/cloudquery/cloudquery/plugins/destination/kafka/v5/client/spec"
	internalPlugin "github.com/cloudquery/cloudquery/plugins/destination/kafka/v5/resources/plugin"
	"github.com/cloudquery/filetypes/v4"
	"github.com/cloudquery/plugin-sdk/v4/plugin"
	"github.com/rs/zerolog"
)

type Client struct {
	plugin.UnimplementedSource

	conf     *sarama.Config
	producer sarama.SyncProducer

	logger zerolog.Logger
	spec   *spec.Spec

	*filetypes.Client
}

func createTLSConfiguration(userSpec *spec.Spec) (*tls.Config, error) {
	t := &tls.Config{
		InsecureSkipVerify: userSpec.InsecureSkipTLSVerify,
	}
	tlsDetails := userSpec.TlsDetails
	if tlsDetails.CertFile != nil && tlsDetails.KeyFile != nil {
		cert, err := tls.LoadX509KeyPair(*tlsDetails.CertFile, *tlsDetails.KeyFile)
		if err != nil {
			return nil, fmt.Errorf("failed to load X509 key pair: %w", err)
		}
		t.Certificates = []tls.Certificate{cert}
	}
	if tlsDetails.CaFile != nil {
		caCertPool, err := loadCertPool(*tlsDetails.CaFile)
		if err != nil {
			return nil, err
		}
		t.RootCAs = caCertPool
	}
	return t, nil
}

func loadCertPool(caFile string) (*x509.CertPool, error) {
	caCert, err := os.ReadFile(caFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read CA file: %w", err)
	}
	caCertPool := x509.NewCertPool()
	if !caCertPool.AppendCertsFromPEM(caCert) {
		return nil, fmt.Errorf("failed to parse CA file %q: no valid PEM certificates found", caFile)
	}
	return caCertPool, nil
}

func newSaramaConfig(userSpec *spec.Spec, logger zerolog.Logger) (*sarama.Config, error) {
	conf := sarama.NewConfig()
	conf.Metadata.Retry.Backoff = time.Millisecond * 500
	conf.Producer.Retry.Max = 1
	conf.Producer.RequiredAcks = sarama.WaitForAll
	conf.Producer.Return.Successes = true
	conf.Metadata.Full = true
	conf.Version = sarama.V2_0_0_0
	conf.ClientID = `cwc|1c04a227-aef8-47a9-9353-e20bbb6a9616|cq-destination-kafka|` + internalPlugin.Version

	if userSpec.TlsDetails.IsEnabled() {
		if userSpec.InsecureSkipTLSVerify {
			logger.Warn().Msg("insecure_skip_tls_verify is set: the Kafka broker certificate will not be verified")
		}
		tlsConfig, err := createTLSConfiguration(userSpec)
		if err != nil {
			return nil, fmt.Errorf("failed to create TLS configuration: %w", err)
		}

		conf.Net.TLS.Enable = true
		conf.Net.TLS.Config = tlsConfig
	} else if userSpec.TlsDetails.HasFiles() {
		logger.Warn().Msg("tls_details sets certificate files but TLS is off: set tls_details.enabled to true to connect over TLS")
	}
	if userSpec.SASLUsername != "" {
		conf.Net.SASL.Enable = true
		conf.Net.SASL.User = userSpec.SASLUsername
		conf.Net.SASL.Password = userSpec.SASLPassword
		conf.Net.SASL.Handshake = true
	}

	return conf, nil
}

func New(_ context.Context, logger zerolog.Logger, s []byte, opts plugin.NewClientOptions) (plugin.Client, error) {
	c := &Client{
		logger: logger.With().Str("module", "dest-kafka").Logger(),
	}
	if opts.NoConnection && isEmptySpec(s) {
		return c, nil
	}

	c.spec = &spec.Spec{}
	if err := json.Unmarshal(s, c.spec); err != nil {
		return nil, fmt.Errorf("failed to unmarshal spec: %w", err)
	}
	if err := c.spec.Validate(); err != nil {
		return nil, err
	}
	c.spec.SetDefaults()

	filetypesClient, err := filetypes.NewClient(&c.spec.FileSpec)
	if err != nil {
		return nil, fmt.Errorf("failed to create filetypes client: %w", err)
	}
	c.Client = filetypesClient

	if opts.NoConnection {
		return c, nil
	}

	if c.spec.Verbose {
		sarama.Logger = NewSaramaLoggerAdapter(logger)
	}

	c.conf, err = newSaramaConfig(c.spec, c.logger)
	if err != nil {
		return nil, err
	}

	c.producer, err = sarama.NewSyncProducer(c.spec.Brokers, c.conf)
	if err != nil {
		return nil, err
	}

	return c, nil
}

func isEmptySpec(s []byte) bool {
	trimmed := bytes.TrimSpace(s)
	return len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null"))
}

func (c *Client) Close(_ context.Context) error {
	if c.producer == nil {
		return nil
	}
	return c.producer.Close()
}
