package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadDefaults(t *testing.T) {
	// Clear environment variables
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/testdb?sslmode=disable")
	t.Setenv("REDIS_ADDR", "localhost:6379")
	os.Unsetenv("ENVIRONMENT")
	os.Unsetenv("LOG_LEVEL")
	os.Unsetenv("REDIS_PASSWORD")

	cfg, err := Load()
	require.NoError(t, err)

	assert.Equal(t, "development", cfg.GetEnvironment())
	assert.Equal(t, "info", cfg.GetLogLevel())
	assert.Equal(t, "localhost:6379", cfg.GetRedisAddr())
	assert.True(t, cfg.IsDevelopment())
	assert.False(t, cfg.IsProduction())
	assert.False(t, cfg.IsStaging())
}

func TestLoadWithCustomEnvironment(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/testdb?sslmode=disable")
	t.Setenv("REDIS_ADDR", "localhost:6379")
	t.Setenv("ENVIRONMENT", "production")
	t.Setenv("LOG_LEVEL", "error")

	cfg, err := Load()
	require.NoError(t, err)

	assert.Equal(t, "production", cfg.GetEnvironment())
	assert.Equal(t, "error", cfg.GetLogLevel())
	assert.False(t, cfg.IsDevelopment())
	assert.True(t, cfg.IsProduction())
}

func TestLoadWithStaging(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://user:pass@staging-host:5432/testdb?sslmode=require")
	t.Setenv("REDIS_ADDR", "redis.staging:6379")
	t.Setenv("ENVIRONMENT", "staging")

	cfg, err := Load()
	require.NoError(t, err)

	assert.Equal(t, "staging", cfg.GetEnvironment())
	assert.True(t, cfg.IsStaging())
	assert.False(t, cfg.IsDevelopment())
	assert.False(t, cfg.IsProduction())
}

func TestValidateMissingDatabaseURL(t *testing.T) {
	t.Setenv("REDIS_ADDR", "localhost:6379")
	os.Unsetenv("DATABASE_URL")

	_, err := Load()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "DATABASE_URL is required")
}

func TestDefaultRedisAddr(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/testdb?sslmode=disable")
	os.Unsetenv("REDIS_ADDR")

	cfg, err := Load()
	require.NoError(t, err)
	// Redis addr has a default value
	assert.Equal(t, "localhost:6379", cfg.GetRedisAddr())
}

func TestValidateInvalidDatabaseURL(t *testing.T) {
	t.Setenv("REDIS_ADDR", "localhost:6379")
	t.Setenv("DATABASE_URL", "invalid-url")

	_, err := Load()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "must start with postgres:// or postgresql://")
}

func TestValidateInvalidEnvironment(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/testdb?sslmode=disable")
	t.Setenv("REDIS_ADDR", "localhost:6379")
	t.Setenv("ENVIRONMENT", "invalid")

	_, err := Load()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "ENVIRONMENT must be one of")
}

func TestValidateInvalidLogLevel(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/testdb?sslmode=disable")
	t.Setenv("REDIS_ADDR", "localhost:6379")
	t.Setenv("LOG_LEVEL", "invalid")

	_, err := Load()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "LOG_LEVEL must be one of")
}

func TestLoadWithRedisPassword(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/testdb?sslmode=disable")
	t.Setenv("REDIS_ADDR", "redis.prod:6379")
	t.Setenv("REDIS_PASSWORD", "secure-password")

	cfg, err := Load()
	require.NoError(t, err)

	assert.Equal(t, "secure-password", cfg.GetRedisPassword())
}

func TestStringRedactsSecrets(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/testdb?sslmode=disable")
	t.Setenv("REDIS_ADDR", "localhost:6379")
	t.Setenv("REDIS_PASSWORD", "secret")

	cfg, err := Load()
	require.NoError(t, err)

	str := cfg.String()
	assert.Contains(t, str, "<redacted>")
	assert.NotContains(t, str, "user:pass")
	assert.NotContains(t, str, "secret")
	assert.Contains(t, str, "localhost:6379")
	assert.Contains(t, str, "development")
}

func TestLogSafeConfig(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/testdb?sslmode=disable")
	t.Setenv("REDIS_ADDR", "localhost:6379")
	t.Setenv("REDIS_PASSWORD", "secret")

	cfg, err := Load()
	require.NoError(t, err)

	logSafe := cfg.LogSafeConfig()
	assert.Equal(t, "<redacted>", logSafe["DatabaseURL"])
	assert.Equal(t, "<redacted>", logSafe["RedisPassword"])
	assert.Equal(t, "localhost:6379", logSafe["RedisAddr"])
	assert.Equal(t, "development", logSafe["Environment"])
}

func TestValidatePostgresqlScheme(t *testing.T) {
	t.Setenv("REDIS_ADDR", "localhost:6379")
	t.Setenv("DATABASE_URL", "postgresql://user:pass@localhost:5432/testdb?sslmode=disable")

	cfg, err := Load()
	require.NoError(t, err)
	assert.NotNil(t, cfg)
}
