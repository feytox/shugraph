package config

import (
	"log/slog"
	"time"

	"github.com/caarlos0/env/v11"
)

type Service struct {
	Name        string `env:"SERVICE_NAME" envDefault:"graph-admin-api"`
	Environment string `env:"DEPLOYMENT_ENVIRONMENT" envDefault:"local"`
}

type Log struct {
	Level   slog.Level `env:"LOG_LEVEL" envDefault:"info"`
	Service Service
}

type Telemetry struct {
	Service Service
	OTLP    OTLP
}

type OTLP struct {
	Endpoint        string `env:"OTEL_EXPORTER_OTLP_ENDPOINT"`
	MetricsEndpoint string `env:"OTEL_EXPORTER_OTLP_METRICS_ENDPOINT"`
	Protocol        string `env:"OTEL_EXPORTER_OTLP_PROTOCOL" envDefault:"http/protobuf"`
	MetricsProtocol string `env:"OTEL_EXPORTER_OTLP_METRICS_PROTOCOL"`
}

func (o OTLP) Enabled() bool {
	return o.Endpoint != "" || o.MetricsEndpoint != ""
}

func (o OTLP) EffectiveMetricsProtocol() string {
	if o.MetricsProtocol != "" {
		return o.MetricsProtocol
	}

	return o.Protocol
}

type HTTP struct {
	Port              int           `env:"PORT" envDefault:"8081"`
	ReadHeaderTimeout time.Duration `env:"HTTP_READ_HEADER_TIMEOUT" envDefault:"5s"`
	ReadTimeout       time.Duration `env:"HTTP_READ_TIMEOUT" envDefault:"10s"`
	WriteTimeout      time.Duration `env:"HTTP_WRITE_TIMEOUT" envDefault:"15s"`
	IdleTimeout       time.Duration `env:"HTTP_IDLE_TIMEOUT" envDefault:"60s"`
	ShutdownTimeout   time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"15s"`
}

type GraphAPI struct {
	URL     string        `env:"GRAPH_API_URL,required,notEmpty"`
	Timeout time.Duration `env:"GRAPH_API_TIMEOUT" envDefault:"5s"`
}

type Serve struct {
	HTTP      HTTP
	GraphAPI  GraphAPI
	Telemetry Telemetry
}

func Load[T any]() (T, error) {
	return env.ParseAs[T]()
}
