package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// Config holds all application configuration
type Config struct {
	// Database configuration
	DatabaseURL string

	// Redis configuration
	RedisAddr     string
	RedisPassword string

	// Application configuration
	Environment string
	LogLevel    string

	// Derived values
	isDevelopment bool
}

// Environment constants
const (
	EnvDevelopment = "development"
	EnvStaging     = "staging"
	EnvProduction  = "production"
)

// LogLevel constants
const (
	LogLevelDebug = "debug"
	LogLevelInfo  = "info"
	LogLevelWarn  = "warn"
	LogLevelError = "error"
)

// Load loads configuration from environment variables and .env files
func Load() (*Config, error) {
	// Try to load from .env file if it exists (development use only)
	_ = godotenv.Load()

	cfg := &Config{
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		RedisAddr:     os.Getenv("REDIS_ADDR"),
		RedisPassword: os.Getenv("REDIS_PASSWORD"),
		Environment:   os.Getenv("ENVIRONMENT"),
		LogLevel:      os.Getenv("LOG_LEVEL"),
	}

	// Set defaults
	if cfg.Environment == "" {
		cfg.Environment = EnvDevelopment
	}
	if cfg.LogLevel == "" {
		cfg.LogLevel = LogLevelInfo
	}
	if cfg.RedisAddr == "" {
		cfg.RedisAddr = "localhost:6379"
	}

	// Set derived values
	cfg.isDevelopment = cfg.Environment == EnvDevelopment

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

// Validate validates the configuration
func (c *Config) Validate() error {
	// Validate DatabaseURL
	if c.DatabaseURL == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}

	// Validate that DatabaseURL is a valid PostgreSQL connection string
	if !strings.Contains(c.DatabaseURL, "postgres://") && !strings.Contains(c.DatabaseURL, "postgresql://") {
		return fmt.Errorf("DATABASE_URL must be a valid PostgreSQL connection string (must start with postgres:// or postgresql://)")
	}

	// Try to parse as URL to validate format
	if _, err := url.Parse(c.DatabaseURL); err != nil {
		return fmt.Errorf("DATABASE_URL is not a valid URI: %w", err)
	}

	// Validate RedisAddr
	if c.RedisAddr == "" {
		return fmt.Errorf("REDIS_ADDR is required")
	}

	// Validate environment value
	switch c.Environment {
	case EnvDevelopment, EnvStaging, EnvProduction:
		// Valid
	default:
		return fmt.Errorf("ENVIRONMENT must be one of: %s, %s, %s; got %q",
			EnvDevelopment, EnvStaging, EnvProduction, c.Environment)
	}

	// Validate log level
	switch c.LogLevel {
	case LogLevelDebug, LogLevelInfo, LogLevelWarn, LogLevelError:
		// Valid
	default:
		return fmt.Errorf("LOG_LEVEL must be one of: %s, %s, %s, %s; got %q",
			LogLevelDebug, LogLevelInfo, LogLevelWarn, LogLevelError, c.LogLevel)
	}

	// Warn if using development configuration in production
	if !c.isDevelopment && c.RedisPassword == "" {
		// This is allowed but should be noted
	}

	return nil
}

// IsDevelopment returns true if the environment is development
func (c *Config) IsDevelopment() bool {
	return c.isDevelopment
}

// IsProduction returns true if the environment is production
func (c *Config) IsProduction() bool {
	return c.Environment == EnvProduction
}

// IsStaging returns true if the environment is staging
func (c *Config) IsStaging() bool {
	return c.Environment == EnvStaging
}

func (c *Config) GetEnvironment() string {
	return c.Environment
}

func (c *Config) GetLogLevel() string {
	return c.LogLevel
}

func (c *Config) GetDatabaseURL() string {
	return c.DatabaseURL
}

func (c *Config) GetRedisAddr() string {
	return c.RedisAddr
}

func (c *Config) GetRedisPassword() string {
	return c.RedisPassword
}

func (c *Config) String() string {
	return fmt.Sprintf("Config{Environment=%s, LogLevel=%s, DatabaseURL=<redacted>, RedisAddr=%s, RedisPassword=<redacted>}",
		c.Environment, c.LogLevel, c.RedisAddr)
}

// LogSafeConfig returns a map of configuration values safe for logging
// (all sensitive values are redacted)
func (c *Config) LogSafeConfig() map[string]string {
	return map[string]string{
		"Environment":   c.Environment,
		"LogLevel":      c.LogLevel,
		"DatabaseURL":   "<redacted>",
		"RedisAddr":     c.RedisAddr,
		"RedisPassword": "<redacted>",
		"IsDevelopment": strconv.FormatBool(c.isDevelopment),
	}
}
