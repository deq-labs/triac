package config

import (
	"errors"
	"strings"

	"github.com/knadh/koanf/providers/env/v2"
	"github.com/knadh/koanf/v2"
)

// Config holds everything triac-edge needs to start.
type Config struct {
	Port        string `koanf:"port"`
	DatabaseURL string `koanf:"database_url"`
	RedisURL    string `koanf:"redis_url"`
}

// Load reads TRIAC_* environment variables and fails fast on missing values.
func Load() (Config, error) {
	k := koanf.New(".")

	// TRIAC_DATABASE_URL -> "database_url"
	err := k.Load(env.Provider(".", env.Opt{
		Prefix: "TRIAC_",
		TransformFunc: func(key, value string) (string, any) {
			return strings.ToLower(strings.TrimPrefix(key, "TRIAC_")), value
		},
	}), nil)
	if err != nil {
		return Config{}, err
	}

	var cfg Config
	if err := k.Unmarshal("", &cfg); err != nil {
		return Config{}, err
	}

	if cfg.Port == "" {
		cfg.Port = "8080" // safe default
	}

	var errs []error
	if cfg.DatabaseURL == "" {
		errs = append(errs, errors.New("TRIAC_DATABASE_URL is required"))
	}
	if cfg.RedisURL == "" {
		errs = append(errs, errors.New("TRIAC_REDIS_URL is required"))
	}
	return cfg, errors.Join(errs...) // nothing when errs is empty
}
