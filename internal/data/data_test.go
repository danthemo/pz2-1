package data

import (
	"os"
	"testing"
)

func TestTaskCRUD(t *testing.T) {
	dbPath := "test_tasks.db"
	// Ensure clean start
	_ = os.Remove(dbPath)
	defer func() {
		_ = os.Remove(dbPath)
	}()

	repo, err := NewRepo(dbPath)
	if err != nil {
		t.Fatalf("Failed to initialize database: %v", err)
	}
	defer repo.Close()

	// 1. Verify initial tasks are seeded
	tasks, err := repo.GetTasks()
	if err != nil {
		t.Fatalf("Failed to fetch initial tasks: %v", err)
	}
	if len(tasks) != 3 {
		t.Errorf("Expected 3 seeded tasks, got %d", len(tasks))
	}

	// 2. Test CreateTask
	newTask, err := repo.CreateTask("Test Task Title", "Test Task Description")
	if err != nil {
		t.Fatalf("Failed to create task: %v", err)
	}
	if newTask.Title != "Test Task Title" || newTask.Description != "Test Task Description" {
		t.Errorf("Task title/description mismatch. Title: %q, Desc: %q", newTask.Title, newTask.Description)
	}
	if newTask.Status != "pending" {
		t.Errorf("Expected status 'pending', got %q", newTask.Status)
	}

	// 3. Test GetTaskByID
	fetchedTask, err := repo.GetTaskByID(newTask.ID)
	if err != nil {
		t.Fatalf("Failed to fetch task by ID: %v", err)
	}
	if fetchedTask.ID != newTask.ID || fetchedTask.Title != newTask.Title {
		t.Errorf("Fetched task does not match created task")
	}

	// 4. Test UpdateTask
	updatedTask, err := repo.UpdateTask(newTask.ID, "completed")
	if err != nil {
		t.Fatalf("Failed to update task: %v", err)
	}
	if updatedTask.Status != "completed" {
		t.Errorf("Expected updated status 'completed', got %q", updatedTask.Status)
	}

	// Verify update persisted
	checkTask, err := repo.GetTaskByID(newTask.ID)
	if err != nil {
		t.Fatalf("Failed to re-fetch task: %v", err)
	}
	if checkTask.Status != "completed" {
		t.Errorf("Persisted status was not 'completed', got %q", checkTask.Status)
	}

	// 5. Test DeleteTask
	err = repo.DeleteTask(newTask.ID)
	if err != nil {
		t.Fatalf("Failed to delete task: %v", err)
	}

	// Verify deletion
	_, err = repo.GetTaskByID(newTask.ID)
	if err == nil {
		t.Error("Expected error when fetching deleted task, got nil")
	}
}
