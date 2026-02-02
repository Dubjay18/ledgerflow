package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestSensitiveDataNotLogged verifies that sensitive configuration
// is never accidentally logged in plain text
func TestSensitiveDataNotLogged(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://admin:secretPassword123@db.example.com:5432/bankdb?sslmode=require")
	t.Setenv("REDIS_ADDR", "redis.example.com:6379")
	t.Setenv("REDIS_PASSWORD", "redisSecretPassword456")
	t.Setenv("ENVIRONMENT", "production")

	cfg, err := Load()
	require.NoError(t, err)

	// Test String() method redacts all secrets
	safeStr := cfg.String()
	assert.NotContains(t, safeStr, "admin")
	assert.NotContains(t, safeStr, "secretPassword123")
	assert.NotContains(t, safeStr, "redisSecretPassword456")
	assert.Contains(t, safeStr, "<redacted>")

	// Test LogSafeConfig() returns redacted values
	logSafe := cfg.LogSafeConfig()
	assert.Equal(t, "<redacted>", logSafe["DatabaseURL"])
	assert.Equal(t, "<redacted>", logSafe["RedisPassword"])
	assert.NotEqual(t, "<redacted>", logSafe["RedisAddr"])
	assert.NotEqual(t, "<redacted>", logSafe["Environment"])

	// Verify actual sensitive values are still accessible via getters
	// (for internal use, not logging)
	assert.Contains(t, cfg.GetDatabaseURL(), "secretPassword123")
	assert.Equal(t, "redisSecretPassword456", cfg.GetRedisPassword())
}

// TestConfigSafeForLogging demonstrates the recommended way to log config
func TestConfigSafeForLogging(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/db?sslmode=disable")
	t.Setenv("REDIS_ADDR", "localhost:6379")

	cfg, err := Load()
	require.NoError(t, err)

	// GOOD: Using LogSafeConfig() for logging
	logSafe := cfg.LogSafeConfig()
	assert.Equal(t, "<redacted>", logSafe["DatabaseURL"])
	assert.Equal(t, "localhost:6379", logSafe["RedisAddr"])

	// GOOD: Using String() method for logging
	safeStr := cfg.String()
	assert.Contains(t, safeStr, "<redacted>")
	assert.NotContains(t, safeStr, "user:pass")
}
