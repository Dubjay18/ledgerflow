# LedgerFlow

This repository includes a docker-compose setup for local development and a comprehensive environment configuration system.

## Quick Start

### 1. Set up Environment Variables

Copy the example environment file and update it for your environment:

```bash
cp .env.example .env
```

The `.env` file will be automatically loaded when the application starts. **Never commit `.env` to version control** - it's already in `.gitignore`.

### 2. Configure Your Environment

Edit `.env` and set the required values:

```bash
# Required: PostgreSQL connection string
DATABASE_URL=postgres://postgres:postgres@localhost:5432/ledgerflow?sslmode=disable

# Required: Redis server address
REDIS_ADDR=localhost:6379

# Optional: Redis password (if authentication is required)
REDIS_PASSWORD=

# Optional: Application environment (development, staging, production)
ENVIRONMENT=development

# Optional: Log level (debug, info, warn, error)
LOG_LEVEL=info
```

### 3. Start Docker Services

```bash
# Start services in background
docker compose up -d

# Check status
docker compose ps

# Check logs
docker compose logs -f redis
docker compose logs -f db
```

### 4. Run the Application

```bash
go run ./cmd/ledgerflow/main.go
```

The application will:
- Load configuration from `.env` file (or environment variables)
- Validate all required configuration values
- Connect to PostgreSQL and Redis
- Start the banking service

## Environment Configuration

### Configuration System

The application uses a centralized configuration system in `pkg/config/config.go` that:

- Loads environment variables from `.env` file (development) or system environment (production)
- Validates all configuration on startup
- Provides safe string representations (sensitive values redacted)
- Supports multiple environments (development, staging, production)

### Environment Variables

All configuration is controlled via environment variables:

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `DATABASE_URL` | Yes | - | PostgreSQL connection string |
| `REDIS_ADDR` | No | `localhost:6379` | Redis server address |
| `REDIS_PASSWORD` | No | Empty | Redis authentication password |
| `ENVIRONMENT` | No | `development` | Environment: development, staging, or production |
| `LOG_LEVEL` | No | `info` | Log level: debug, info, warn, or error |

### Database Configuration

For **development**:
```
DATABASE_URL=postgres://postgres:postgres@localhost:5432/core_bank?sslmode=disable
```

For **production**:
```
DATABASE_URL=postgres://user:password@prod-host:5432/core_bank?sslmode=require
```

**Important**: Always use `sslmode=require` in production!

### Redis Configuration

For **development** (no authentication):
```
REDIS_ADDR=localhost:6379
```

For **production** (with authentication):
```
REDIS_ADDR=redis.example.com:6379
REDIS_PASSWORD=your_secure_password
```

## Security Notes

### Environment Variable Secrets

- **Never** commit `.env` file to version control (it's in `.gitignore`)
- **Never** hardcode secrets or credentials
- **Never** log sensitive values (database URLs, passwords, etc.)
- Keep `.env` file permissions restricted: `chmod 600 .env`

### Production Configuration

- Use strong, randomly generated passwords
- Use SSL/TLS for all connections (`sslmode=require`)
- Enable Redis authentication
- Use a dedicated database user with minimal privileges
- Rotate credentials regularly
- Use a secret management system (AWS Secrets Manager, HashiCorp Vault, etc.)

### Development vs Production

The application behaves differently based on the `ENVIRONMENT` variable:

- **development**: Defaults provided for local testing
- **staging**: Production-like configuration recommended
- **production**: Stricter validation, no defaults for critical values


