package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

const (
	minPort     = 1
	maxPort     = 65535
	defaultPort = 3000
	portEnvKey  = "PORT"
)

type Config struct {
	HTTP HTTP
}

type HTTP struct {
	Port              int
	ReadHeaderTimeout time.Duration
	IdleTimeout       time.Duration
	ShutdownTimeout   time.Duration
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("load .env: %w", err)
	}

	cfg := &Config{
		HTTP: HTTP{
			Port: defaultPort,

			ReadHeaderTimeout: 5 * time.Second,
			IdleTimeout:       60 * time.Second,
			ShutdownTimeout:   10 * time.Second,
		},
	}

	if v := os.Getenv(portEnvKey); v != "" {
		p, err := strconv.Atoi(v)
		if err != nil || p < minPort || p > maxPort {
			return nil, fmt.Errorf("invalid %s %q: must be a number from %d to %d", portEnvKey, v, minPort, maxPort)
		}
		cfg.HTTP.Port = p
	}

	return cfg, nil
}
