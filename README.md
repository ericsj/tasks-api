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

1. Clone the repository and move to root folder

2. Download dependencies

   ```bash
   go mod download
   ```

3. Build the application

   ```bash
   go build ./cmd/api
   ```

4. Run the application

   ```bash
   go run ./cmd/api
   ```

## Running tests

All tests:

```bash
go test ./...
```

All tests with verbose output:

```bash
go test -v ./...
```
