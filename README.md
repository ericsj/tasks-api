# Tasks API

A RESTful API written in Go that supports CRUD operations for the "tasks" entity. It also includes endpoints for registration and login.

**PS: This is a WIP project and I'm aware of the low test coverage. I am gradually increasing the coverage whenever I have time.**

## Features

- Persistante data storage using PostgreSQL
- JWT authentication
- Swagger documentation
- Cursor-based pagination
- Protection agains IDOR (Insecure direct object reference)
- Organization following clean architecture approach

## Entities

Task:

- ID
- Title
- Description
- Done
- User ID

User

- ID
- Email
- PasswordHash (internal)
- CreatedAt (internal)

## Architecture

The code is split into layers following clean architecture:

```text
cmd/
├── api/ entry point (main.go)
internal/
├── domain/ entity and error types and interfaces for the use cases implemented in service layer
├── httpapi/ connects the https requests to the appropriate services, and deals with their output
├── repository/ data persistance layer
├── auth/ JWT authentication and password encrypt/decrypt
├── service/ use cases implementations

```

## Automated tests

The project contains unit tests fo the httpapi, repository and service layers. Besides that, it contains E2E tests in the cmd/api folder. In the "Running tests" section below there are instructions on how to run them.

## Data models and endpoints schema

Run the API locally and go to <a href="https://tasks-api-869c.vercel.app/swagger/index.html">live demo Swagger page</a>

## Local Setup

**Prerequisites**: Go (version 1.27) and Docker installed.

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

6. Open in browser the Swagger page on address <a href="https://localhost:8080/swagger">localhost:8080/swagger</a> and test the API.

### Building

```bash
go build ./cmd/api
```

### Running tests

**Trerequisite**: start database container

```bash
docker compose up -d
```

All tests:

```bash
go test ./...
```

Tests of a single folder:

```bash
go test ./cmd/api
```

All tests with verbose output:

```bash
go test -v ./...
```
