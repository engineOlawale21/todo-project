// todo.go
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// Todo represents a single task item.
type Todo struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description,omitempty"`
	Completed   bool      `json:"completed"`
	CreatedAt   time.Time `json:"created_at"`
	CompletedAt time.Time `json:"completed_at,omitempty"`
}

// TodoList is a slice of Todo items.
type TodoList []Todo

const storageFile = "todos.json"

// Load reads the to-do list from storage file
func (l *TodoList) Load() error {
	data, err := os.ReadFile(storageFile)
	if err != nil {
		// If the file doesn't exist, start with an empty list
		if os.IsNotExist(err) {
			*l = TodoList{}
			return nil
		}
		return fmt.Errorf("error reading file: %w", err)
	}
	return json.Unmarshal(data, l)
}

// Save writes the current to-do list to the storage file.
func (l *TodoList) Save() error {
	data, err := json.MarshalIndent(l, "", " ")
	if err != nil {
		return fmt.Errorf("error marshaling to JSON: %w", err)
	}
	return os.WriteFile(storageFile, data, 0644)
}

func (l *TodoList) Add(title string) {
	nextID := 1
	if len(*l) > 0 {
		// Simple logic to find the next ID (last item's ID + 1)
		nextID = (*l)[len(*l)-1].ID + 1
	}

	todo := Todo{
		ID:        nextID,
		Title:     title,
		Completed: false,
		CreatedAt: time.Now(),
	}
	*l = append(*l, todo)
}

// Complete marks a Todo item by ID as completed.
func (l *TodoList) Complete(id int) error {
	for i, t := range *l {
		if t.ID == id {
			if !t.Completed {
				(*l)[i].Completed = true
				(*l)[i].CompletedAt = time.Now()
			}
			return nil
		}
	}
	return fmt.Errorf("todo item with ID %d not found", id)
}
