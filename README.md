# Ainyx - User Management API

A simple REST API built with Go that manages users and calculates their age dynamically from their date of birth.

## Tech Stack

- **Go 1.20+** 
- **GoFiber** - HTTP framework
- **MySQL** - Database
- **SQLC** - Type-safe SQL
- **Zap** - Logging
- **Validator** - Input validation
- **Docker** - Containerization

## Features

- ✅ RESTful API with clean architecture
- ✅ Dynamic age calculation from date of birth
- ✅ Pagination support for listing users
- ✅ Request ID tracking across requests
- ✅ Request duration logging
- ✅ Input validation
- ✅ Docker support with docker-compose
- ✅ Unit tests for business logic

## Getting Started

### Prerequisites

- Go 1.20 or higher
- MySQL 8.0+
- A MySQL client (optional, for running migrations)

### Database Setup

First, create the database and table:

```sql
CREATE DATABASE ainyx;
USE ainyx;

CREATE TABLE users (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  name TEXT NOT NULL,
  dob DATE NOT NULL
);
```

You can run this via MySQL Workbench or command line:
```bash
mysql -u root -p < db/migrations/0001_create_users.sql
```

### Configuration

Create a `.env` file in the project root (or set environment variables):

```env
DB_DSN=root:yourpassword@tcp(127.0.0.1:3306)/ainyx?parseTime=true
PORT=3000
```

> **Note:** Replace `yourpassword` with your actual MySQL password. If your password contains special characters like `@`, use it directly - the driver handles it.

### Running the Application

**Option 1: Local Development**

```bash
# Install dependencies
go mod tidy

# Run in development mode
go run ./cmd/server

# Or build and run
go build -o ainyx.exe ./cmd/server
./ainyx.exe
```

The server will start on `http://localhost:3000` (or whatever PORT you set).

**Option 2: Using Docker**

```bash
# Build and run with docker-compose
docker-compose up --build

# Run in background
docker-compose up -d

# Stop containers
docker-compose down

# View logs
docker-compose logs -f app
```

Docker will automatically:
- Set up MySQL database
- Run migrations
- Start the API server on port 3000

## Running Tests

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test ./... -cover

# Run specific package tests
go test ./internal/service -v

# Run benchmarks
go test ./internal/service -bench=.
```

## API Documentation

### Create User

Creates a new user with name and date of birth.

```http
POST /users
Content-Type: application/json

{
  "name": "Alice",
  "dob": "1990-05-10"
}
```

**Response** (201 Created):
```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10"
}
```

### Get User

Retrieves a user by ID. The age is calculated dynamically based on the current date.

```http
GET /users/:id
```

**Response** (200 OK):
```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10",
  "age": 35
}
```

### List Users

Returns all users with their calculated ages.

**Without Pagination:**
```http
GET /users
```

**Response** (200 OK):
```json
[
  {
    "id": 1,
    "name": "Alice",
    "dob": "1990-05-10",
    "age": 35
  },
  {
    "id": 2,
    "name": "Bob",
    "dob": "1985-12-25",
    "age": 39
  }
]
```

**With Pagination:**
```http
GET /users?limit=10&offset=0
```

**Response** (200 OK):
```json
{
  "data": [
    {
      "id": 1,
      "name": "Alice",
      "dob": "1990-05-10",
      "age": 35
    }
  ],
  "total": 50,
  "limit": 10,
  "offset": 0
}
```

Query Parameters:
- `limit` - Number of records to return (default: all)
- `offset` - Number of records to skip (default: 0)

### Update User

Updates an existing user's information.

```http
PUT /users/:id
Content-Type: application/json

{
  "name": "Alice Smith",
  "dob": "1991-03-15"
}
```

**Response** (200 OK):
```json
{
  "id": 1,
  "name": "Alice Smith",
  "dob": "1991-03-15"
}
```

### Delete User

Deletes a user by ID.

```http
DELETE /users/:id
```

**Response:** 204 No Content

### Request Headers

All responses include an `X-Request-ID` header for request tracking:

```http
X-Request-ID: 550e8400-e29b-41d4-a716-446655440000
```

You can also pass your own request ID:
```bash
curl -H "X-Request-ID: my-custom-id" http://localhost:3000/users
```

## Testing

### Using PowerShell (Windows)

```powershell
# Create a user
$body = '{"name":"John Doe","dob":"1995-06-15"}'
Invoke-RestMethod -Uri http://localhost:3000/users -Method POST -Body $body -ContentType "application/json"

# Get user with age
Invoke-RestMethod -Uri http://localhost:3000/users/1

# List all users
Invoke-RestMethod -Uri http://localhost:3000/users

# Update user
$body = '{"name":"John Updated","dob":"1995-06-20"}'
Invoke-RestMethod -Uri http://localhost:3000/users/1 -Method PUT -Body $body -ContentType "application/json"

# List users with pagination
Invoke-RestMethod -Uri "http://localhost:3000/users?limit=5&offset=0"

# Track request with custom ID
$headers = @{"X-Request-ID"="my-tracking-id"}
Invoke-RestMethod -Uri http://localhost:3000/users/1 -Headers $headers
```

### Using curl

```bash
# Create user
curl -X POST http://localhost:3000/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice","dob":"1990-05-10"}'

# Get user
curl http://localhost:3000/users/1

# List users
curl http://localhost:3000/users

# Update user
curl -X PUT http://localhost:3000/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice Smith","dob":"1990-05-10"}'

# Delete user
curl -X DELETE http://localhost:3000/users/1

# Pagination
curl "http://localhost:3000/users?limit=10&offset=0"

# With custom request ID
curl -H "X-Request-ID: my-id" http://localhost:3000/users/1
```

## Project Structure

```
.
├── cmd/
│   └── server/
│       └── main.go              # Application entry point
├── config/                      # Config files (if needed)
├── db/
│   ├── migrations/              # SQL migrations
│   │   └── 0001_create_users.sql
│   └── sqlc/                    # Database access layer
│       ├── queries.sql
│       └── queries.go
├── internal/
│   ├── handler/                 # HTTP handlers
│   │   └── user_handler.go
│   ├── service/                 # Business logic
│   │   ├── user_service.go
│   │   └── user_service_test.go # Unit tests
│   ├── routes/                  # Route setup
│   │   └── routes.go
│   ├── models/                  # Data models
│   │   └── user.go
│   ├── middleware/              # Custom middleware
│   │   ├── logger.go
│   │   └── request_id.go
│   └── logger/                  # Logger configuration
│       └── logger.go
├── .env.example                 # Environment variables template
├── .dockerignore
├── Dockerfile
├── docker-compose.yml
├── go.mod
├── go.sum
└── README.md
```

## Middleware

### Request ID Middleware

Automatically generates a unique UUID for each request and injects it into the response headers as `X-Request-ID`. This is useful for:
- Request tracing across logs
- Debugging specific requests
- Correlating frontend and backend logs

### Request Logger Middleware

Logs every HTTP request with:
- Request ID
- HTTP method and path
- Response status code
- Request duration (in milliseconds and human-readable format)
- Client IP address

Example log output:
```json
{
  "level": "info",
  "ts": 1761298798.154,
  "caller": "server/main.go:62",
  "msg": "request",
  "request_id": "550e8400-e29b-41d4-a716-446655440000",
  "method": "GET",
  "path": "/users/1",
  "status": 200,
  "duration_ms": 12,
  "duration": "12.5ms",
  "ip": "127.0.0.1"
}
```

## How It Works

### Age Calculation

The age is calculated dynamically when fetching user data. It compares the current date with the date of birth:

1. Calculate year difference
2. Check if birthday has occurred this year
3. Subtract 1 from age if birthday hasn't happened yet

This ensures the age is always accurate based on the current date.

### Architecture

The project follows a clean architecture pattern:

- **Handler layer** - Handles HTTP requests/responses and validation
- **Service layer** - Contains business logic (like age calculation)
- **Repository layer** - Database operations (SQLC-style queries)

This separation makes the code maintainable and testable.

## Common Issues

### Port Already in Use

If you get an error about port 8080 (or 3000) being in use, change the PORT in your `.env` file:

```env
PORT=3001
```

### MySQL Connection Failed

Make sure:
- MySQL is running
- Your credentials in `.env` are correct
- The database `ainyx` exists
- Add `parseTime=true` to your DSN for proper date handling

### Go Command Not Found

Add Go to your PATH:
```powershell
$env:Path += ";C:\Program Files\Go\bin"
```

For permanent access, add it to your system environment variables.

## Future Improvements

- [x] Add pagination for listing users
- [x] Add unit tests
- [x] Add Docker support
- [x] Add request tracking with request IDs
- [x] Log request duration for monitoring
- [ ] Implement user search/filter
- [ ] Add API documentation with Swagger
- [ ] Implement soft delete
- [ ] Add integration tests
- [ ] Add rate limiting
- [ ] Add authentication/authorization

## Contributing

This was built as part of a learning exercise. Feel free to fork and improve!

## License

This project is open source and available for educational purposes.
