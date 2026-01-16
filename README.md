# golang-chi-template

A personal template for my golang-chi backend projects to speed up development.

## Prerequisites

- Go 1.25.5 (or higher)
- Chi
- SQLC
- GOOSE
- PGX (PostgreSQL Driver)
- Docker + Docker Compose

## Initial Setup

Create docker-compose.yaml file:

```yaml
services:
  db:
    image: postgres:17-alpine
    container_name: your_container_name
    env_file:
      - .env
    ports:
      - "{---<YOUR:PORT>---}"
    volumes:
      - pgdata:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U $$POSTGRES_USER -d $$POSTGRES_DB"]
      interval: 5s
      timeout: 5s
      retries: 5

volumes:
  pgdata:
    name: your_container_name
```

Create .env file:

```env
APP_PORT=APP_PORT
APP_ENV=development

POSTGRES_USER=POSTGRES_USER
POSTGRES_PASSWORD=POSTGRES_PASSWORD
POSTGRES_DB=POSTGRES_DB

GOOSE_DBSTRING="host=localhost user=POSTGRES_USER password=POSTGRES_PASSWORD dbname=POSTGRES_DB timezone=Asia/Jakarta port=port sslmode=disable"
GOOSE_DRIVER=pgx
GOOSE_MIGRATION_DIR=./internal/repo/migrations
```

Create `go.mod`:

```bash
go mod init "<project-name>"
```

Get all dependencies:

```bash
go mod tidy
```

**Note:** Don't forget to update the internal package imports to match your project name from `go mod init` above. And regenerate the sqlc queries when you make changes to the `query.sql` file, same as goose migrations.

## Running the Database

First, set up the `docker-compose.yaml` file, then use:

```bash
docker-compose up -d db
```

## Running the Server

On Windows:

```bash
go run .\cmd\.
```

On Linux:

```bash
go run ./cmd/*.go
```
