# Quick Reference Guide

## Starting the Application

```bash
# Start both PostgreSQL and the API
docker-compose up -d

# View logs
docker-compose logs -f

# Stop the application
docker-compose down

# Stop and remove volumes (clears database)
docker-compose down -v
```

## Testing the API

### Health Check
```bash
curl http://localhost:8080/health
```

### Create Tasks
```bash
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{"title":"Learn Go","description":"Build a CRUD API"}'
```

### Get All Tasks
```bash
curl http://localhost:8080/api/v1/tasks
```

### Get Completed Tasks
```bash
curl http://localhost:8080/api/v1/tasks?completed=true
```

### Get Single Task
```bash
curl http://localhost:8080/api/v1/tasks/1
```

### Update Task
```bash
curl -X PUT http://localhost:8080/api/v1/tasks/1 \
  -H "Content-Type: application/json" \
  -d '{"completed":true}'
```

### Delete Task
```bash
curl -X DELETE http://localhost:8080/api/v1/tasks/1
```

## Development Commands

### Run locally (without Docker)
```bash
# Start only PostgreSQL
docker-compose up postgres -d

# Run the app
go run cmd/api/main.go
```

### Install dependencies
```bash
go mod download
```

### Build the application
```bash
go build -o main ./cmd/api
./main
```

### View container status
```bash
docker-compose ps
```

### View PostgreSQL logs
```bash
docker-compose logs postgres
```

### Connect to PostgreSQL directly
```bash
docker exec -it crud_postgres psql -U postgres -d taskdb
```

## Useful SQL Commands (in psql)

```sql
-- List all tables
\dt

-- View tasks table
SELECT * FROM tasks;

-- Count tasks
SELECT COUNT(*) FROM tasks;

-- Exit psql
\q
```
