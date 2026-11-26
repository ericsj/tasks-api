# Tasks API

A minimal REST API built with **Go** that handles CRUD operations for the task entity.

## Architecture

The code is split into layers so business rules don't depend on the framework or the database:

```text
cmd/
├── api/ entry point (main.go)
internal/
├── domain types
├── httpapi connects the https requests to the appropriate services, and deals with their output
├── repository data persistance layer
├── service business rules

```

## Local Setup

**Prerequisites**: Go installed (version 1.27)

### Running Locally

1. Clone the repository and move to root folder

2. Download dependencies

   ```bash
   go mod download
   ```

3. Create .env file and add environment variables (use .env.example as reference)

4. Start database container

   ```bash
   docker compose up -d
   ```

5. Run the application

   ```bash
   go run ./cmd/api
   ```

### Building

```bash
go build ./cmd/api
```

### Running tests

All tests:

```bash
go test ./...
```

All tests with verbose output:

```bash
go test -v ./...
```

## Data models and endpoint

Run the API locally and go to <a href="http://localhost:8080/swagger">localhost:8080/swagger</a> page
