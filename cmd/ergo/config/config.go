package config

import (
	"log"
	"time"

	"github.com/caarlos0/env"
)

type Config struct {
	Port           string        `env:"PORT" envDefault:"8080"`
	RequestTimeout time.Duration `env:"REQUEST_TIMEOUT" envDefault:"5s"`
}

func Parse() *Config {
	cfg := Config{}
	if err := env.Parse(&cfg); err != nil {
		log.Panicf("unable to parse config: %v", err)
	}
	return &cfg
}
