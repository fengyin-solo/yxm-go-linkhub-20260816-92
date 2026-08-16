package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Addr             string
	DataFile         string
	SaveInterval     time.Duration
	AuthToken        string
	RequestTimeout   time.Duration
	ShutdownTimeout  time.Duration
	RateLimit        int
	RateWindow       time.Duration
	LogLevel         string
	MaxBodyBytes     int64
	Base62Length     int
}

func Default() Config {
	return Config{
		Addr:            ":8080",
		DataFile:        "linkhub-data.json",
		SaveInterval:    30 * time.Second,
		AuthToken:       "",
		RequestTimeout:  15 * time.Second,
		ShutdownTimeout: 10 * time.Second,
		RateLimit:       120,
		RateWindow:      time.Minute,
		LogLevel:        "info",
		MaxBodyBytes:    1 << 20,
		Base62Length:    6,
	}
}

func Load() (Config, error) {
	cfg := Default()

	setEnv := func(field *string, key string) {
		if v := os.Getenv(key); v != "" {
			*field = v
		}
	}
	setEnv(&cfg.Addr, "LINKHUB_ADDR")
	setEnv(&cfg.LogLevel, "LINKHUB_LOG_LEVEL")

	if v, ok := os.LookupEnv("LINKHUB_DATA_FILE"); ok {
		cfg.DataFile = v
	}
	if v := os.Getenv("LINKHUB_AUTH_TOKEN"); v != "" {
		cfg.AuthToken = v
	}
	if v := os.Getenv("LINKHUB_RATE_LIMIT"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return cfg, fmt.Errorf("parse LINKHUB_RATE_LIMIT: %w", err)
		}
		cfg.RateLimit = n
	}
	if v := os.Getenv("LINKHUB_RATE_WINDOW"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return cfg, fmt.Errorf("parse LINKHUB_RATE_WINDOW: %w", err)
		}
		cfg.RateWindow = d
	}
	if v := os.Getenv("LINKHUB_SAVE_INTERVAL"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return cfg, fmt.Errorf("parse LINKHUB_SAVE_INTERVAL: %w", err)
		}
		cfg.SaveInterval = d
	}
	if v := os.Getenv("LINKHUB_REQUEST_TIMEOUT"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return cfg, fmt.Errorf("parse LINKHUB_REQUEST_TIMEOUT: %w", err)
		}
		cfg.RequestTimeout = d
	}
	if v := os.Getenv("LINKHUB_SHUTDOWN_TIMEOUT"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return cfg, fmt.Errorf("parse LINKHUB_SHUTDOWN_TIMEOUT: %w", err)
		}
		cfg.ShutdownTimeout = d
	}
	if v := os.Getenv("LINKHUB_MAX_BODY_BYTES"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return cfg, fmt.Errorf("parse LINKHUB_MAX_BODY_BYTES: %w", err)
		}
		cfg.MaxBodyBytes = n
	}
	if v := os.Getenv("LINKHUB_BASE62_LENGTH"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return cfg, fmt.Errorf("parse LINKHUB_BASE62_LENGTH: %w", err)
		}
		cfg.Base62Length = n
	}

	if err := cfg.Validate(); err != nil {
		return cfg, err
	}
	return cfg, nil
}

func (c Config) Validate() error {
	if c.Addr == "" {
		return fmt.Errorf("config: addr must not be empty")
	}
	if c.SaveInterval <= 0 || c.RequestTimeout <= 0 || c.ShutdownTimeout <= 0 {
		return fmt.Errorf("config: timeouts must be positive")
	}
	if c.RateLimit < 0 {
		return fmt.Errorf("config: rate limit must not be negative")
	}
	if c.RateWindow <= 0 {
		return fmt.Errorf("config: rate window must be positive")
	}
	if c.Base62Length < 3 || c.Base62Length > 16 {
		return fmt.Errorf("config: base62 length must be 3-16")
	}
	switch strings.ToLower(c.LogLevel) {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("config: unsupported log level %q", c.LogLevel)
	}
	return nil
}

func (c Config) AuthEnabled() bool         { return c.AuthToken != "" }
func (c Config) PersistenceEnabled() bool { return c.DataFile != "" }
