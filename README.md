## Build

```bash
make build
```

## Local Development

### Quick Start with Docker Compose (Recommended)

Run the application with PostgreSQL database locally:

```bash
docker-compose up
```

This will:

- Start a PostgreSQL database on port 5432
- Start the application on port 8080
- Automatically connect the app to the database

Access the application at: http://localhost:8080

To run in the background:

```bash
docker-compose up -d
```

To stop and remove containers:

```bash
docker-compose down
```

To stop and remove containers + volumes (clears database):

```bash
docker-compose down -v
```

### Manual Development

If you prefer to run without Docker:

```bash
make run
```

Note: For manual development, you'll need to set up your own PostgreSQL database and set the `DATABASE_URI` environment variable.

### Development Features

The Docker Compose setup includes:

- **PostgreSQL Database**: Ready-to-use database instance
- **Health Checks**: Database health monitoring
- **Environment Configuration**: Pre-configured database connection
- **Isolated Development**: Clean containerized environment

### Development Database Access

Connect to the PostgreSQL database directly:

```bash
# Using psql
docker-compose exec postgres psql -U devuser -d deployment_demo

# Or using any PostgreSQL client with these credentials:
# Host: localhost
# Port: 5432
# Database: deployment_demo
# Username: devuser
# Password: devpassword
```

## Build Docker image

```bash
docker build \
  --build-arg VERSION=$(git describe --tags --abbrev=0 2>/dev/null || echo "0.0.0") \
  --build-arg COMMIT_SHA=$(git rev-parse --short HEAD 2>/dev/null || echo "0000000") \
  --build-arg BUILD_ENV=development \
  -t deployment-demo .
```

## Run Docker image

```bash
docker run -p 8080:8080 deployment-demo
```

## Database Configuration

The application requires a PostgreSQL database connection via the `DATABASE_URI` environment variable.

| Variable       | Required | Description                        |
| -------------- | -------- | ---------------------------------- |
| `DATABASE_URI` | **Yes**  | Complete PostgreSQL connection URI |

Example URI format:

```
postgresql://username:password@hostname:port/database?sslmode=require
```

### Example

```bash
docker run \
  -p 8080:8080 \
  -e DATABASE_URI="postgresql://username:password@hostname:5432/database?sslmode=require" \
  deployment-demo
```

## Health Check

The `/healthz` endpoint performs:

1. Database connectivity check
2. Database query execution (`SELECT 1`)

Returns:

- `200 OK` with "ok" body when all checks pass
- `503 Service Unavailable` when database is not available or health check fails
