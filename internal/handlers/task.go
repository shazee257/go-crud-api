package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/shazee257/go-crud-api/internal/database"
	"github.com/shazee257/go-crud-api/internal/models"
	"github.com/gorilla/mux"
)

// CreateTask handles POST /tasks - creates a new task
func CreateTask(w http.ResponseWriter, r *http.Request) {
	var req models.CreateTaskRequest

	// Decode request body
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	defer r.Body.Close()

	// Validate request
	if err := req.Validate(); err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Insert task into database
	query := `
		INSERT INTO tasks (title, description, completed, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, title, description, completed, created_at, updated_at
	`

	var task models.Task
	now := time.Now()

	err := database.DB.QueryRow(
		query,
		req.Title,
		req.Description,
		false,
		now,
		now,
	).Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&task.Completed,
		&task.CreatedAt,
		&task.UpdatedAt,
	)

	if err != nil {
		log.Printf("Error creating task: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to create task")
		return
	}

	respondWithJSON(w, http.StatusCreated, task)
}

// GetTasks handles GET /tasks - retrieves all tasks
func GetTasks(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters for filtering
	completedParam := r.URL.Query().Get("completed")

	var query string
	var rows *sql.Rows
	var err error

	if completedParam != "" {
		// Filter by completed status
		completed := completedParam == "true"
		query = `
			SELECT id, title, description, completed, created_at, updated_at
			FROM tasks
			WHERE completed = $1
			ORDER BY created_at DESC
		`
		rows, err = database.DB.Query(query, completed)
	} else {
		// Get all tasks
		query = `
			SELECT id, title, description, completed, created_at, updated_at
			FROM tasks
			ORDER BY created_at DESC
		`
		rows, err = database.DB.Query(query)
	}

	if err != nil {
		log.Printf("Error fetching tasks: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to fetch tasks")
		return
	}
	defer rows.Close()

	tasks := []models.Task{}
	for rows.Next() {
		var task models.Task
		if err := rows.Scan(
			&task.ID,
			&task.Title,
			&task.Description,
			&task.Completed,
			&task.CreatedAt,
			&task.UpdatedAt,
		); err != nil {
			log.Printf("Error scanning task: %v", err)
			continue
		}
		tasks = append(tasks, task)
	}

	if err = rows.Err(); err != nil {
		log.Printf("Error iterating tasks: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to process tasks")
		return
	}

	respondWithJSON(w, http.StatusOK, tasks)
}

// GetTask handles GET /tasks/{id} - retrieves a single task by ID
func GetTask(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid task ID")
		return
	}

	query := `
		SELECT id, title, description, completed, created_at, updated_at
		FROM tasks
		WHERE id = $1
	`

	var task models.Task
	err = database.DB.QueryRow(query, id).Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&task.Completed,
		&task.CreatedAt,
		&task.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Task not found")
		return
	} else if err != nil {
		log.Printf("Error fetching task: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to fetch task")
		return
	}

	respondWithJSON(w, http.StatusOK, task)
}

// UpdateTask handles PUT /tasks/{id} - updates an existing task
func UpdateTask(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid task ID")
		return
	}

	var req models.UpdateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	defer r.Body.Close()

	// Check if task exists
	var exists bool
	err = database.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM tasks WHERE id = $1)", id).Scan(&exists)
	if err != nil {
		log.Printf("Error checking task existence: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Database error")
		return
	}
	if !exists {
		respondWithError(w, http.StatusNotFound, "Task not found")
		return
	}

	// Build dynamic update query
	query := `
		UPDATE tasks
		SET updated_at = $1
	`
	args := []interface{}{time.Now()}
	argIndex := 2

	if req.Title != nil {
		query += ", title = $" + strconv.Itoa(argIndex)
		args = append(args, *req.Title)
		argIndex++
	}

	if req.Description != nil {
		query += ", description = $" + strconv.Itoa(argIndex)
		args = append(args, *req.Description)
		argIndex++
	}

	if req.Completed != nil {
		query += ", completed = $" + strconv.Itoa(argIndex)
		args = append(args, *req.Completed)
		argIndex++
	}

	query += " WHERE id = $" + strconv.Itoa(argIndex)
	args = append(args, id)

	query += " RETURNING id, title, description, completed, created_at, updated_at"

	var task models.Task
	err = database.DB.QueryRow(query, args...).Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&task.Completed,
		&task.CreatedAt,
		&task.UpdatedAt,
	)

	if err != nil {
		log.Printf("Error updating task: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update task")
		return
	}

	respondWithJSON(w, http.StatusOK, task)
}

// DeleteTask handles DELETE /tasks/{id} - deletes a task
func DeleteTask(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid task ID")
		return
	}

	query := "DELETE FROM tasks WHERE id = $1"
	result, err := database.DB.Exec(query, id)
	if err != nil {
		log.Printf("Error deleting task: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to delete task")
		return
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		log.Printf("Error getting rows affected: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Database error")
		return
	}

	if rowsAffected == 0 {
		respondWithError(w, http.StatusNotFound, "Task not found")
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]string{"message": "Task deleted successfully"})
}

// respondWithError sends an error response in JSON format
func respondWithError(w http.ResponseWriter, code int, message string) {
	respondWithJSON(w, code, map[string]string{"error": message})
}

// respondWithJSON sends a JSON response
func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, err := json.Marshal(payload)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error": "Failed to marshal response"}`))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}
