package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig
	Postgres PostgresConfig
	Redis    RedisConfig
	Crypto   CryptoConfig
	Workers  WorkerConfig
	SMTP     SMTPConfig
	Otel     OtelConfig
	Log      LogConfig
}

type ServerConfig struct {
	Addr            string        `mapstructure:"ADDR"`
	ReadTimeout     time.Duration `mapstructure:"READ_TIMEOUT"`
	WriteTimeout    time.Duration `mapstructure:"WRITE_TIMEOUT"`
	ShutdownTimeout time.Duration `mapstructure:"SHUTDOWN_TIMEOUT"`
}

type PostgresConfig struct {
	DSN             string        `mapstructure:"POSTGRES_DSN"`
	MaxOpenConns    int32         `mapstructure:"POSTGRES_MAX_OPEN"`
	MinConns        int32         `mapstructure:"POSTGRES_MIN_CONNS"`
	ConnMaxLifetime time.Duration `mapstructure:"POSTGRES_CONN_LIFETIME"`
}

type RedisConfig struct {
	Addr           string `mapstructure:"REDIS_ADDR"`
	Password       string `mapstructure:"REDIS_PASSWORD"`
	DB             int    `mapstructure:"REDIS_DB"`
	SMSStream      string `mapstructure:"REDIS_SMS_STREAM"`
	RetryStream    string `mapstructure:"REDIS_RETRY_STREAM"`
	DLQStream      string `mapstructure:"REDIS_DLQ_STREAM"`
	DeliveryStream string `mapstructure:"REDIS_DELIVERY_STREAM"`
}

type CryptoConfig struct {
	CredentialEncryptionKey string `mapstructure:"CREDENTIAL_ENCRYPTION_KEY"`
}

type WorkerConfig struct {
	HealthCheckInterval  time.Duration `mapstructure:"WORKER_HEALTH_INTERVAL"`
	HealthCheckTimeout   time.Duration `mapstructure:"WORKER_HEALTH_TIMEOUT"`
	CreditPollInterval   time.Duration `mapstructure:"WORKER_CREDIT_INTERVAL"`
	DeliveryPollInterval time.Duration `mapstructure:"WORKER_DELIVERY_INTERVAL"`
	RetryMaxAttempts     int           `mapstructure:"WORKER_RETRY_MAX_ATTEMPTS"`
	RetryBaseDelay       time.Duration `mapstructure:"WORKER_RETRY_BASE_DELAY"`
	RetryMaxDelay        time.Duration `mapstructure:"WORKER_RETRY_MAX_DELAY"`
	MessageTTL           time.Duration `mapstructure:"WORKER_MESSAGE_TTL"`
}

type SMTPConfig struct {
	Host     string `mapstructure:"SMTP_HOST"`
	Port     int    `mapstructure:"SMTP_PORT"`
	Username string `mapstructure:"SMTP_USERNAME"`
	Password string `mapstructure:"SMTP_PASSWORD"`
	From     string `mapstructure:"SMTP_FROM"`
}

type OtelConfig struct {
	Endpoint    string `mapstructure:"OTEL_EXPORTER_OTLP_ENDPOINT"`
	ServiceName string `mapstructure:"OTEL_SERVICE_NAME"`
	Enabled     bool   `mapstructure:"OTEL_ENABLED"`
}

type LogConfig struct {
	Level  string `mapstructure:"LOG_LEVEL"`
	Format string `mapstructure:"LOG_FORMAT"`
}

func Load() (*Config, error) {
	v := viper.New()
	v.AutomaticEnv()

	setDefaults(v)

	_ = v.ReadInConfig()

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("config: unmarshal: %w", err)
	}

	if err := validate(&cfg); err != nil {
		return nil, fmt.Errorf("config: validate: %w", err)
	}

	return &cfg, nil
}

func setDefaults(v *viper.Viper) {
	v.SetDefault("ADDR", ":8080")
	v.SetDefault("READ_TIMEOUT", "30s")
	v.SetDefault("WRITE_TIMEOUT", "30s")
	v.SetDefault("SHUTDOWN_TIMEOUT", "15s")

	v.SetDefault("POSTGRES_MAX_OPEN", 25)
	v.SetDefault("POSTGRES_MIN_CONNS", 5)
	v.SetDefault("POSTGRES_CONN_LIFETIME", "5m")

	v.SetDefault("REDIS_ADDR", "localhost:6379")
	v.SetDefault("REDIS_DB", 0)
	v.SetDefault("REDIS_SMS_STREAM", "usop:sms")
	v.SetDefault("REDIS_RETRY_STREAM", "usop:retry")
	v.SetDefault("REDIS_DLQ_STREAM", "usop:dlq")
	v.SetDefault("REDIS_DELIVERY_STREAM", "usop:delivery")

	v.SetDefault("WORKER_HEALTH_INTERVAL", "30s")
	v.SetDefault("WORKER_HEALTH_TIMEOUT", "10s")
	v.SetDefault("WORKER_CREDIT_INTERVAL", "5m")
	v.SetDefault("WORKER_DELIVERY_INTERVAL", "60s")
	v.SetDefault("WORKER_RETRY_MAX_ATTEMPTS", 5)
	v.SetDefault("WORKER_RETRY_BASE_DELAY", "30s")
	v.SetDefault("WORKER_RETRY_MAX_DELAY", "30m")
	v.SetDefault("WORKER_MESSAGE_TTL", "72h")

	v.SetDefault("SMTP_PORT", 587)
	v.SetDefault("OTEL_SERVICE_NAME", "usop-api")
	v.SetDefault("OTEL_ENABLED", false)
	v.SetDefault("LOG_LEVEL", "info")
	v.SetDefault("LOG_FORMAT", "json")
}

func validate(cfg *Config) error {
	if cfg.Postgres.DSN == "" {
		return fmt.Errorf("POSTGRES_DSN is required")
	}
	if cfg.Crypto.CredentialEncryptionKey == "" {
		return fmt.Errorf("CREDENTIAL_ENCRYPTION_KEY is required")
	}
	return nil
}
