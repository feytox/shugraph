package config

import (
	"log/slog"
	"time"

	"github.com/caarlos0/env/v11"

	"github.com/feytox/shugraph/backend/graph-api/internal/domain"
)

type Service struct {
	Name        string `env:"SERVICE_NAME" envDefault:"graph-api"`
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

type Database struct {
	URL             string        `env:"DATABASE_URL,required,notEmpty"`
	MaxConns        int32         `env:"DB_MAX_CONNS" envDefault:"10"`
	MinConns        int32         `env:"DB_MIN_CONNS" envDefault:"1"`
	MaxConnLifetime time.Duration `env:"DB_MAX_CONN_LIFETIME" envDefault:"30m"`
	ConnectTimeout  time.Duration `env:"DB_CONNECT_TIMEOUT" envDefault:"5s"`
}

type HTTP struct {
	Port              int           `env:"PORT" envDefault:"8080"`
	ReadHeaderTimeout time.Duration `env:"HTTP_READ_HEADER_TIMEOUT" envDefault:"5s"`
	ReadTimeout       time.Duration `env:"HTTP_READ_TIMEOUT" envDefault:"10s"`
	WriteTimeout      time.Duration `env:"HTTP_WRITE_TIMEOUT" envDefault:"15s"`
	IdleTimeout       time.Duration `env:"HTTP_IDLE_TIMEOUT" envDefault:"60s"`
	ShutdownTimeout   time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"15s"`
}

type Groups struct {
	Window  time.Duration `env:"GROUP_WINDOW" envDefault:"24h"`
	Farm    Farm          `envPrefix:"FARM_"`
	Address Address       `envPrefix:"ADDRESS_"`
	Ring    Ring          `envPrefix:"RING_"`
	Chain   Chain         `envPrefix:"CHAIN_"`
	Risk    Risk
}

type Farm struct {
	MinClients          int `env:"MIN_CLIENTS" envDefault:"3"`
	MinCollectorSenders int `env:"MIN_COLLECTOR_SENDERS" envDefault:"2"`
}

type Address struct {
	MinClients          int           `env:"MIN_CLIENTS" envDefault:"4"`
	MinDevices          int           `env:"MIN_DEVICES" envDefault:"2"`
	BurstWindow         time.Duration `env:"BURST_WINDOW" envDefault:"60m"`
	MinCollectorSenders int           `env:"MIN_COLLECTOR_SENDERS" envDefault:"2"`
}

type Ring struct {
	MinAccounts         int `env:"MIN_ACCOUNTS" envDefault:"3"`
	MaxAccounts         int `env:"MAX_ACCOUNTS" envDefault:"5"`
	MinRounds           int `env:"MIN_ROUNDS" envDefault:"2"`
	MinPreservedPercent int `env:"MIN_PRESERVED_PERCENT" envDefault:"90"`
	MaxPreservedPercent int `env:"MAX_PRESERVED_PERCENT" envDefault:"110"`
}

type Chain struct {
	MinTransferCount    int           `env:"MIN_TRANSFER_COUNT" envDefault:"3"`
	MinPreservedPercent int           `env:"MIN_PRESERVED_PERCENT" envDefault:"90"`
	MaxPreservedPercent int           `env:"MAX_PRESERVED_PERCENT" envDefault:"110"`
	TimeWindow          time.Duration `env:"TIME_WINDOW" envDefault:"60m"`
}

func (g Groups) Rules() domain.GroupRules {
	return domain.GroupRules{
		Window: g.Window,
		Farm: domain.FarmRules{
			MinClients:          g.Farm.MinClients,
			MinCollectorSenders: g.Farm.MinCollectorSenders,
		},
		Address: domain.AddressRules{
			MinClients:          g.Address.MinClients,
			MinDevices:          g.Address.MinDevices,
			BurstWindow:         g.Address.BurstWindow,
			MinCollectorSenders: g.Address.MinCollectorSenders,
		},
		Ring: domain.RingRules(g.Ring),
		Chain: domain.ChainRules{
			MinTransferCount:    g.Chain.MinTransferCount,
			MinPreservedPercent: g.Chain.MinPreservedPercent,
			MaxPreservedPercent: g.Chain.MaxPreservedPercent,
			TimeWindow:          g.Chain.TimeWindow,
		},
		Risk: g.Risk.Rules(),
	}
}

type Serve struct {
	Database  Database
	HTTP      HTTP
	Groups    Groups
	Telemetry Telemetry
}

type Migrate struct {
	Database Database
}

func Load[T any]() (T, error) {
	return env.ParseAs[T]()
}
