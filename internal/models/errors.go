package models

import "errors"

var (
	// ErrTitleRequired is returned when title is empty
	ErrTitleRequired = errors.New("title is required")

	// ErrTaskNotFound is returned when a task is not found
	ErrTaskNotFound = errors.New("task not found")
)
