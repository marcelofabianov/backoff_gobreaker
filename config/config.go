package config

import (
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	General        GeneralConfig        `mapstructure:"general"`
	Worker         WorkerConfig         `mapstructure:"worker"`
	CircuitBreaker CircuitBreakerConfig `mapstructure:"circuitbreaker"`
}

type GeneralConfig struct {
	Env string `mapstructure:"env"`
}

type WorkerConfig struct {
	Concurrency    int           `mapstructure:"concurrency"`
	RetryAttempts  int           `mapstructure:"retryattempts"`
	RetryDelay     time.Duration `mapstructure:"retrydelay"`
	ProcessTimeout time.Duration `mapstructure:"processtimeout"`
}

type CircuitBreakerConfig struct {
	MaxRequests uint32        `mapstructure:"maxrequests"`
	Interval    time.Duration `mapstructure:"interval"`
	Timeout     time.Duration `mapstructure:"timeout"`
	ReadyToTrip int           `mapstructure:"readytotrip"`
}

func LoadConfig(path string) (*Config, error) {
	v := viper.New()

	v.SetDefault("general.env", "development")

	v.SetDefault("circuitbreaker.maxrequests", 100)
	v.SetDefault("circuitbreaker.interval", "10s")
	v.SetDefault("circuitbreaker.timeout", "60s")
	v.SetDefault("circuitbreaker.readytotrip", 5)

	v.SetDefault("worker.concurrency", 10)
	v.SetDefault("worker.retryattempts", 3)
	v.SetDefault("worker.retrydelay", "5s")
	v.SetDefault("worker.processtimeout", "30s")

	v.SetConfigName(".env")
	v.SetConfigType("env")
	v.AddConfigPath(path)

	v.SetEnvPrefix("APP")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()
	v.AllowEmptyEnv(true)

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, err
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
