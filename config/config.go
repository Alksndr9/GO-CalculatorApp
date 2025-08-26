package config

import "github.com/caarlos0/env"

type Config struct {
	PG          *PG    `envPrefix:"PG_"`
	HTTPAddress string `env:"HTTP_ADDR,required"`
}

type PG struct {
	Host     string `env:"PG_HOST,required"`
	Port     string `env:"PG_PORT,required"`
	User     string `env:"PG_USER,required"`
	Password string `env:"PG_PASSWORD,required"`
	Database string `env:"PG_DATABASE,required"`
}

func New() (*Config, error) {
	cfg := &Config{
		PG: &PG{},
	}
	err := env.Parse(cfg)
	if err != nil {
		return nil, err
	}

	return cfg, err
}
