# User Management API

A production-quality RESTful API in Go for managing users with name and date of birth (DOB), with dynamic age calculation.

## Tech Stack

- **Go 1.21+** - Programming language
- **GoFiber** - Fast HTTP framework
- **PostgreSQL** - Database
- **SQLC** - Type-safe SQL code generation
- **Uber Zap** - Structured logging
- **go-playground/validator** - Input validation
- **Docker** - Containerization

## Project Structure

```
.
├── cmd/
│   └── server/
│       └── main.go           # Application entry point
├── config/
│   └── config.go             # Configuration management
├── db/
│   ├── migrations/           # SQL migration files
│   └── sqlc/                 # SQLC configuration and generated code
├── internal/
│   ├── handler/              # HTTP handlers (thin layer)
│   ├── service/              # Business logic layer
│   ├── repository/           # Data access layer
│   ├── routes/               # Route definitions
│   ├── middleware/           # Custom middleware
│   ├── models/               # Request/Response models
│   └── logger/               # Zap logger setup
├── Dockerfile
├── docker-compose.yml
├── go.mod
├── go.sum
└── README.md
```

## Prerequisites

- Go 1.21 or higher
- PostgreSQL 15 or higher
- Docker & Docker Compose (optional)

## Setup Instructions

### Option 1: Using Docker Compose (Recommended)

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd user-api
   ```

2. **Start the services**
   ```bash
   docker-compose up -d
   ```

   This will:
   - Start PostgreSQL with the `userdb` database
   - Run database migrations automatically
   - Build and start the API server

3. **Verify the API is running**
   ```bash
   curl http://localhost:3000/health
   ```

### Option 2: Local Development

1. **Install dependencies**
   ```bash
   go mod download
   ```

2. **Set up PostgreSQL**
   
   Create a database:
   ```sql
   CREATE DATABASE userdb;
   ```

3. **Run database migrations**
   ```bash
   psql -U postgres -d userdb -f db/migrations/001_create_users_table.up.sql
   ```

4. **Configure environment**
   
   Copy the example environment file:
   ```bash
   cp .env.example .env
   ```
   
   Edit `.env` with your database credentials:
   ```
   SERVER_PORT=3000
   DATABASE_URL=postgres://postgres:postgres@localhost:5432/userdb?sslmode=disable
   LOG_LEVEL=info
   ```

5. **Run the server**
   ```bash
   go run cmd/server/main.go
   ```

## Database Migrations

### Apply migrations
```bash
psql -U postgres -d userdb -f db/migrations/001_create_users_table.up.sql
```

### Rollback migrations
```bash
psql -U postgres -d userdb -f db/migrations/001_create_users_table.down.sql
```

## Regenerating SQLC Code

If you modify the SQL queries, regenerate the Go code:

```bash
# Install sqlc if not already installed
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest

# Generate code
cd db/sqlc
sqlc generate
```

## API Endpoints

### Health Check
```
GET /health
```

### Create User
```
POST /users
Content-Type: application/json

{
  "name": "John Doe",
  "dob": "1990-05-15"
}
```

**Response (201 Created):**
```json
{
  "id": 1,
  "name": "John Doe",
  "dob": "1990-05-15"
}
```

### Get User by ID
```
GET /users/:id
```

**Response (200 OK):**
```json
{
  "id": 1,
  "name": "John Doe",
  "dob": "1990-05-15",
  "age": 34
}
```

### List All Users (with Pagination)
```
GET /users?page=1&page_size=10
```

**Response (200 OK):**
```json
{
  "users": [
    {
      "id": 1,
      "name": "John Doe",
      "dob": "1990-05-15",
      "age": 34
    }
  ],
  "total": 1,
  "page": 1,
  "page_size": 10,
  "total_pages": 1
}
```

### Update User
```
PUT /users/:id
Content-Type: application/json

{
  "name": "John Smith",
  "dob": "1990-06-20"
}
```

**Response (200 OK):**
```json
{
  "id": 1,
  "name": "John Smith",
  "dob": "1990-06-20"
}
```

### Delete User
```
DELETE /users/:id
```

**Response: 204 No Content**

## Example API Requests (cURL)

### Create a user
```bash
curl -X POST http://localhost:3000/users \
  -H "Content-Type: application/json" \
  -d '{"name": "Alice Johnson", "dob": "1995-08-22"}'
```

### Get a user
```bash
curl http://localhost:3000/users/1
```

### List all users
```bash
curl "http://localhost:3000/users?page=1&page_size=10"
```

### Update a user
```bash
curl -X PUT http://localhost:3000/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name": "Alice Smith", "dob": "1995-08-22"}'
```

### Delete a user
```bash
curl -X DELETE http://localhost:3000/users/1
```

## Error Responses

### 400 Bad Request
```json
{
  "error": "validation failed",
  "details": {
    "Name": "Name is required",
    "DOB": "DOB must be a valid date in YYYY-MM-DD format"
  }
}
```

### 404 Not Found
```json
{
  "error": "user not found"
}
```

### 500 Internal Server Error
```json
{
  "error": "failed to create user"
}
```

## Features

- **Dynamic Age Calculation**: Age is calculated on-the-fly based on DOB and current date
- **Pagination**: List endpoint supports pagination with `page` and `page_size` query parameters
- **Request ID**: Every request gets a unique ID in the `X-Request-ID` header
- **Structured Logging**: All operations are logged with context using Uber Zap
- **Input Validation**: Request validation using go-playground/validator
- **Graceful Shutdown**: Server handles SIGINT/SIGTERM for clean shutdown
- **Health Check**: `/health` endpoint for load balancer health checks

## Running Tests

```bash
go test ./... -v
```

### Run specific tests
```bash
go test ./internal/service -v -run TestCalculateAge
```

## Architecture

The application follows clean architecture principles:

1. **Handler Layer** (`internal/handler/`): Thin HTTP handlers that parse requests and return responses
2. **Service Layer** (`internal/service/`): Business logic including age calculation
3. **Repository Layer** (`internal/repository/`): Data access abstraction over SQLC-generated code
4. **Models** (`internal/models/`): Request/Response DTOs

## License

MIT
