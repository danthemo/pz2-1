package data

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	_ "modernc.org/sqlite"
)

type Task struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

type Repo struct {
	db *sql.DB
}

// NewRepo opens the database and initializes schema.
func NewRepo(dbPath string) (*Repo, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	repo := &Repo{
		db: db,
	}

	if err := repo.initSchema(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	return repo, nil
}

func (r *Repo) Close() error {
	return r.db.Close()
}

func (r *Repo) initSchema() error {
	query := `CREATE TABLE IF NOT EXISTS tasks (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		description TEXT,
		status TEXT NOT NULL DEFAULT 'pending',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	_, err := r.db.Exec(query)
	if err != nil {
		return err
	}

	// Seed tasks if empty
	var taskCount int
	err = r.db.QueryRow("SELECT COUNT(*) FROM tasks").Scan(&taskCount)
	if err != nil {
		return err
	}

	if taskCount == 0 {
		log.Println("Seeding initial tasks...")
		initialTasks := []struct {
			Title       string
			Description string
			Status      string
		}{
			{
				Title:       "Скомпилировать Go-приложение для Linux",
				Description: "Использовать кросс-компиляцию: GOOS=linux GOARCH=amd64 go build.",
				Status:      "completed",
			},
			{
				Title:       "Настроить unit-файл systemd",
				Description: "Создать tasks.service, определить пути запуска, переменные окружения и авторестарт.",
				Status:      "in_progress",
			},
			{
				Title:       "Выполнить деплой на VPS",
				Description: "Скопировать исполняемый файл и конфигурационные файлы на удаленный Linux-сервер по SSH.",
				Status:      "pending",
			},
		}

		for _, t := range initialTasks {
			_, err = r.db.Exec("INSERT INTO tasks (title, description, status) VALUES (?, ?, ?)", t.Title, t.Description, t.Status)
			if err != nil {
				return fmt.Errorf("failed to seed task: %w", err)
			}
		}
	}

	return nil
}

// GetTasks returns all tasks sorted by ID.
func (r *Repo) GetTasks() ([]Task, error) {
	rows, err := r.db.Query("SELECT id, title, description, status, created_at FROM tasks ORDER BY id ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []Task
	for rows.Next() {
		var t Task
		var desc sql.NullString
		var createdAtStr string
		if err := rows.Scan(&t.ID, &t.Title, &desc, &t.Status, &createdAtStr); err != nil {
			return nil, err
		}
		t.Description = desc.String
		t.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAtStr)
		if t.CreatedAt.IsZero() {
			t.CreatedAt, _ = time.Parse(time.RFC3339, createdAtStr)
		}
		tasks = append(tasks, t)
	}
	return tasks, nil
}

// GetTaskByID retrieves a single task by ID.
func (r *Repo) GetTaskByID(id int64) (Task, error) {
	var t Task
	var desc sql.NullString
	var createdAtStr string
	err := r.db.QueryRow("SELECT id, title, description, status, created_at FROM tasks WHERE id = ?", id).
		Scan(&t.ID, &t.Title, &desc, &t.Status, &createdAtStr)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Task{}, errors.New("task not found")
		}
		return Task{}, err
	}
	t.Description = desc.String
	t.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAtStr)
	if t.CreatedAt.IsZero() {
		t.CreatedAt, _ = time.Parse(time.RFC3339, createdAtStr)
	}
	return t, nil
}

// CreateTask inserts a new task and returns the created task details.
func (r *Repo) CreateTask(title, description string) (Task, error) {
	if title == "" {
		return Task{}, errors.New("task title cannot be empty")
	}
	res, err := r.db.Exec("INSERT INTO tasks (title, description, status) VALUES (?, ?, 'pending')", title, description)
	if err != nil {
		return Task{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return Task{}, err
	}
	return r.GetTaskByID(id)
}

// UpdateTask changes the status of an existing task.
func (r *Repo) UpdateTask(id int64, status string) (Task, error) {
	if status == "" {
		return Task{}, errors.New("task status cannot be empty")
	}
	res, err := r.db.Exec("UPDATE tasks SET status = ? WHERE id = ?", status, id)
	if err != nil {
		return Task{}, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return Task{}, err
	}
	if affected == 0 {
		return Task{}, errors.New("task not found")
	}
	return r.GetTaskByID(id)
}

// DeleteTask deletes a task by ID.
func (r *Repo) DeleteTask(id int64) error {
	res, err := r.db.Exec("DELETE FROM tasks WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return errors.New("task not found")
	}
	return nil
}
