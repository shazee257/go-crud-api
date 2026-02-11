# Go CRUD API with PostgreSQL

A simple RESTful CRUD API built with Go and PostgreSQL, containerized with Docker. This project is designed for learning purposes and demonstrates best practices for building web applications in Go.

## Features

- RESTful API endpoints for task management (Create, Read, Update, Delete)
- PostgreSQL database with Docker
- Clean architecture with separated concerns
- Error handling and validation
- Health check endpoint
- Request logging middleware
- Environment-based configuration

## Project Structure

```
.
├── cmd/
│   └── api/
│       └── main.go              # Application entry point
├── internal/
│   ├── database/
│   │   └── postgres.go          # Database connection and schema
│   ├── handlers/
│   │   └── task.go              # HTTP request handlers
│   └── models/
│       ├── task.go              # Data models
│       └── errors.go            # Custom error definitions
├── docker-compose.yml           # Docker Compose configuration
├── Dockerfile                   # Go application container
├── .env.example                 # Example environment variables
└── README.md                    # This file
```

## Prerequisites

- Docker and Docker Compose
- Go 1.21+ (for local development)
- cURL or Postman (for testing)

## Getting Started

### 1. Clone and Setup

```bash
# Navigate to the project directory
cd go-lang

# Copy environment variables
cp .env.example .env
```

### 2. Install Dependencies

```bash
go mod download
```

### 3. Run with Docker Compose

```bash
# Start both PostgreSQL and the API
docker-compose up --build

# Or run in detached mode
docker-compose up -d --build
```

The API will be available at `http://localhost:8080`

### 4. Run Locally (without Docker)

```bash
# Start PostgreSQL only
docker-compose up postgres -d

# Run the Go application
go run cmd/api/main.go
```

## API Endpoints

### Health Check
```bash
GET /health
```

### Tasks

#### Create a Task
```bash
POST /api/v1/tasks
Content-Type: application/json

{
  "title": "Learn Go",
  "description": "Build a CRUD API with Go and PostgreSQL"
}
```

#### Get All Tasks
```bash
GET /api/v1/tasks

# Filter by completion status
GET /api/v1/tasks?completed=true
GET /api/v1/tasks?completed=false
```

#### Get a Single Task
```bash
GET /api/v1/tasks/{id}
```

#### Update a Task
```bash
PUT /api/v1/tasks/{id}
Content-Type: application/json

{
  "title": "Updated title",
  "description": "Updated description",
  "completed": true
}
```

All fields are optional in the update request.

#### Delete a Task
```bash
DELETE /api/v1/tasks/{id}
```

## Example Usage

```bash
# Create a task
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{"title":"Learn Docker","description":"Master containerization"}'

# Get all tasks
curl http://localhost:8080/api/v1/tasks

# Get a specific task
curl http://localhost:8080/api/v1/tasks/1

# Update a task
curl -X PUT http://localhost:8080/api/v1/tasks/1 \
  -H "Content-Type: application/json" \
  -d '{"completed":true}'

# Delete a task
curl -X DELETE http://localhost:8080/api/v1/tasks/1

# Get completed tasks
curl http://localhost:8080/api/v1/tasks?completed=true
```

## Environment Variables

| Variable     | Description            | Default     |
|-------------|------------------------|-------------|
| DB_HOST     | Database host          | localhost   |
| DB_PORT     | Database port          | 5432        |
| DB_USER     | Database username      | postgres    |
| DB_PASSWORD | Database password      | postgres    |
| DB_NAME     | Database name          | taskdb      |
| SERVER_PORT | API server port        | 8080        |

## Database Schema

### Tasks Table

| Column      | Type         | Description                    |
|------------|--------------|--------------------------------|
| id         | SERIAL       | Primary key                    |
| title      | VARCHAR(255) | Task title (required)          |
| description| TEXT         | Task description               |
| completed  | BOOLEAN      | Completion status (default: false) |
| created_at | TIMESTAMP    | Creation timestamp             |
| updated_at | TIMESTAMP    | Last update timestamp          |

## Development

### Run Tests
```bash
go test ./...
```

### Build the Application
```bash
go build -o main ./cmd/api
```

### Stop Docker Containers
```bash
docker-compose down

# Remove volumes (deletes database data)
docker-compose down -v
```

## Technologies Used

- **Go 1.21**: Programming language
- **PostgreSQL 15**: Database
- **Gorilla Mux**: HTTP router and URL matcher
- **Docker & Docker Compose**: Containerization
- **database/sql**: Go standard library for SQL

## Learning Points

This project demonstrates:

1. **Clean Architecture**: Separation of concerns with handlers, models, and database layers
2. **RESTful API Design**: Proper HTTP methods and status codes
3. **Database Operations**: SQL queries with parameterized statements
4. **Error Handling**: Comprehensive error handling and logging
5. **Docker Integration**: Multi-container applications with Docker Compose
6. **Environment Configuration**: External configuration via environment variables
7. **Middleware**: Request logging middleware
8. **Graceful Shutdown**: Proper cleanup on application exit

## Next Steps for Learning

- Add unit and integration tests
- Implement authentication and authorization (JWT)
- Add pagination for list endpoints
- Implement request validation with a library like validator
- Add migrations tool (e.g., golang-migrate)
- Implement CORS middleware
- Add Swagger/OpenAPI documentation
- Implement rate limiting
- Add caching layer (Redis)
- Deploy to cloud platforms (AWS, GCP, Azure)

## License

This project is for educational purposes.
