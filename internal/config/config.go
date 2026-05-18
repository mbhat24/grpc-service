package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

type Server struct {
	Host         string        `mapstructure:"host"`
	Port         int           `mapstructure:"port"`
	TLSCert      string        `mapstructure:"tls_cert"`
	TLSKey       string        `mapstructure:"tls_key"`
	TLSClientCA  string        `mapstructure:"tls_client_ca"`
	EnableTLS    bool          `mapstructure:"enable_tls"`
	EnableMTLS   bool          `mapstructure:"enable_mtls"`
	MaxConnAge   time.Duration `mapstructure:"max_conn_age"`
	ReadTimeout  time.Duration `mapstructure:"read_timeout"`
	WriteTimeout time.Duration `mapstructure:"write_timeout"`
}

type Client struct {
	Target       string        `mapstructure:"target"`
	TLSCert      string        `mapstructure:"tls_cert"`
	TLSKey       string        `mapstructure:"tls_key"`
	TLSCA        string        `mapstructure:"tls_ca"`
	EnableTLS    bool          `mapstructure:"enable_tls"`
	Timeout      time.Duration `mapstructure:"timeout"`
	RetryCount   int           `mapstructure:"retry_count"`
	RetryBackoff time.Duration `mapstructure:"retry_backoff"`
}

type Log struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"`
}

type Config struct {
	Server Server `mapstructure:"server"`
	Client Client `mapstructure:"client"`
	Log    Log    `mapstructure:"log"`
}

func Load(path string) (*Config, error) {
	v := viper.New()
	v.SetConfigFile(path)

	v.SetDefault("server.host", "0.0.0.0")
	v.SetDefault("server.port", 50051)
	v.SetDefault("server.enable_tls", false)
	v.SetDefault("server.enable_mtls", false)
	v.SetDefault("server.max_conn_age", time.Hour)
	v.SetDefault("server.read_timeout", 30*time.Second)
	v.SetDefault("server.write_timeout", 30*time.Second)

	v.SetDefault("client.target", "localhost:50051")
	v.SetDefault("client.enable_tls", false)
	v.SetDefault("client.timeout", 10*time.Second)
	v.SetDefault("client.retry_count", 3)
	v.SetDefault("client.retry_backoff", time.Second)

	v.SetDefault("log.level", "info")
	v.SetDefault("log.format", "json")

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("read config: %w", err)
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}
	return &cfg, nil
}
