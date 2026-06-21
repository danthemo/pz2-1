package data

import (
	"context"
	cryptorand "crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	mathrand "math/rand/v2"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
	_ "modernc.org/sqlite"
)

var ErrCommentNotFound = errors.New("comment not found")

type User struct {
	Username     string
	PasswordHash string
}

type Comment struct {
	ID        int64     `json:"id"`
	Author    string    `json:"author"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

type Task struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

type Session struct {
	Username  string    `json:"username"`
	CSRFToken string    `json:"csrf_token"`
	CreatedAt time.Time `json:"created_at"`
}

type Repo struct {
	db       *sql.DB
	rdb      *redis.Client
	sessions map[string]Session
	mu       sync.RWMutex
}

// NewRepo opens the database and initializes Redis connection (gracefully degrading if Redis is offline).
func NewRepo(dbPath, redisAddr string) (*Repo, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	var rdb *redis.Client
	if redisAddr != "" {
		rdb = redis.NewClient(&redis.Options{
			Addr:         redisAddr,
			DialTimeout:  2 * time.Second,
			ReadTimeout:  2 * time.Second,
			WriteTimeout: 2 * time.Second,
		})

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		if err := rdb.Ping(ctx).Err(); err != nil {
			log.Printf("Warning: Redis offline at %s (%v). Graceful degradation enabled (SQL fallback).", redisAddr, err)
			rdb = nil
		} else {
			log.Printf("Connected to Redis successfully at %s", redisAddr)
		}
	}

	repo := &Repo{
		db:       db,
		rdb:      rdb,
		sessions: make(map[string]Session),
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
	// Create tables
	queries := []string{
		`CREATE TABLE IF NOT EXISTS users (
			username TEXT PRIMARY KEY,
			password_hash TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS comments (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			author TEXT NOT NULL,
			content TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE TABLE IF NOT EXISTS tasks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			description TEXT,
			status TEXT NOT NULL DEFAULT 'pending',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);`,
	}

	for _, query := range queries {
		_, err := r.db.Exec(query)
		if err != nil {
			return err
		}
	}

	// Seed default user: student / student
	var exists bool
	err := r.db.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE username = ?)", "student").Scan(&exists)
	if err != nil {
		return err
	}

	if !exists {
		log.Println("Seeding default user 'student'...")
		hashed := hashPassword("student")
		_, err = r.db.Exec("INSERT INTO users (username, password_hash) VALUES (?, ?)", "student", hashed)
		if err != nil {
			return fmt.Errorf("failed to seed user: %w", err)
		}
	}

	// Seed comments if empty
	var commentCount int
	err = r.db.QueryRow("SELECT COUNT(*) FROM comments").Scan(&commentCount)
	if err != nil {
		return err
	}

	if commentCount == 0 {
		log.Println("Seeding initial comments...")
		initialComments := []struct {
			Author  string
			Content string
		}{
			{
				Author:  "Преподаватель Адышкин С.С.",
				Content: "Добро пожаловать на практическое занятие №9! Попробуйте войти под учётными данными student / student.",
			},
			{
				Author:  "Анонимный Хакер",
				Content: "Отличный сайт! Но я оставлю здесь XSS скрипт для теста: <script>alert('XSS Успешна!')</script>",
			},
		}

		for _, c := range initialComments {
			_, err = r.db.Exec("INSERT INTO comments (author, content) VALUES (?, ?)", c.Author, c.Content)
			if err != nil {
				return fmt.Errorf("failed to seed comments: %w", err)
			}
		}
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
				Title:       "Изучить отличия REST и GraphQL",
				Description: "Сравнить подходы к извлечению данных, обработке ошибок и документации.",
				Status:      "completed",
			},
			{
				Title:       "Реализовать REST эндпоинты",
				Description: "Создать обработчики для CRUD операций над задачами.",
				Status:      "in_progress",
			},
			{
				Title:       "Настроить GraphQL схему",
				Description: "Добавить типы, запросы и мутации для задач с использованием graphql-go.",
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

// Authenticate verifies user credentials and returns true if valid.
func (r *Repo) Authenticate(username, password string) bool {
	var hash string
	err := r.db.QueryRow("SELECT password_hash FROM users WHERE username = ?", username).Scan(&hash)
	if err != nil {
		return false
	}
	return hash == hashPassword(password)
}

// CreateSession generates a new session and CSRF token for the authenticated user.
func (r *Repo) CreateSession(username string) (string, string, error) {
	sessionToken, err := generateRandomHex(32)
	if err != nil {
		return "", "", err
	}

	csrfToken, err := generateRandomHex(32)
	if err != nil {
		return "", "", err
	}

	sess := Session{
		Username:  username,
		CSRFToken: csrfToken,
		CreatedAt: time.Now(),
	}

	// 1. Try to save session in Redis
	if r.rdb != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		key := "session:" + sessionToken
		dataBytes, err := json.Marshal(sess)
		if err == nil {
			err = r.rdb.Set(ctx, key, dataBytes, 1*time.Hour).Err()
			if err != nil {
				log.Printf("Warning: Failed to save session in Redis: %v. Storing in local map.", err)
			}
		}
	}

	// 2. Always store in local memory as fallback/backup
	r.mu.Lock()
	r.sessions[sessionToken] = sess
	r.mu.Unlock()

	return sessionToken, csrfToken, nil
}

// GetSession retrieves session details by token.
func (r *Repo) GetSession(sessionToken string) (Session, bool) {
	// 1. Try to read from Redis
	if r.rdb != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		key := "session:" + sessionToken
		val, err := r.rdb.Get(ctx, key).Result()
		if err == nil {
			var sess Session
			if err := json.Unmarshal([]byte(val), &sess); err == nil {
				return sess, true
			}
		} else if err != redis.Nil {
			log.Printf("[SESSION DEGRADATION] Redis error: %v. Falling back to local store.", err)
		}
	}

	// 2. Fall back to local memory store
	r.mu.RLock()
	sess, ok := r.sessions[sessionToken]
	r.mu.RUnlock()
	return sess, ok
}

// DeleteSession destroys a session.
func (r *Repo) DeleteSession(sessionToken string) {
	// 1. Remove from Redis
	if r.rdb != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		key := "session:" + sessionToken
		_ = r.rdb.Del(ctx, key).Err()
	}

	// 2. Remove from local memory store
	r.mu.Lock()
	delete(r.sessions, sessionToken)
	r.mu.Unlock()
}

// GetComments returns comments sorted by creation date.
func (r *Repo) GetComments() ([]Comment, error) {
	rows, err := r.db.Query("SELECT id, author, content, created_at FROM comments ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []Comment
	for rows.Next() {
		var c Comment
		var createdAtStr string
		if err := rows.Scan(&c.ID, &c.Author, &c.Content, &createdAtStr); err != nil {
			return nil, err
		}
		c.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAtStr)
		if c.CreatedAt.IsZero() {
			c.CreatedAt, _ = time.Parse(time.RFC3339, createdAtStr)
		}
		comments = append(comments, c)
	}
	return comments, nil
}

// GetCommentByID retrieves a single comment by ID using the Cache-Aside strategy.
func (r *Repo) GetCommentByID(id int64) (Comment, string, error) {
	key := fmt.Sprintf("comment:%d", id)
	var c Comment
	var cacheStatus = "MISS"
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// 1. Try to read from Redis (gracefully fallback if Redis is nil or errors)
	if r.rdb != nil {
		val, err := r.rdb.Get(ctx, key).Result()
		if err == nil {
			// Cache Hit!
			if err := json.Unmarshal([]byte(val), &c); err == nil {
				return c, "HIT", nil
			}
		} else if err != redis.Nil {
			// Redis connection lost or errored -> Degrade to DB
			log.Printf("[CACHE DEGRADATION] Redis error: %v. Falling back to DB.", err)
			cacheStatus = "FALLBACK"
		}
	} else {
		cacheStatus = "FALLBACK"
	}

	// 2. Fetch from SQLite Database
	var createdAtStr string
	err := r.db.QueryRow("SELECT id, author, content, created_at FROM comments WHERE id = ?", id).
		Scan(&c.ID, &c.Author, &c.Content, &createdAtStr)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Comment{}, cacheStatus, ErrCommentNotFound
		}
		return Comment{}, cacheStatus, err
	}
	c.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAtStr)
	if c.CreatedAt.IsZero() {
		c.CreatedAt, _ = time.Parse(time.RFC3339, createdAtStr)
	}

	// 3. Populate Cache if it was a MISS (and Redis is available)
	if cacheStatus == "MISS" && r.rdb != nil {
		dataBytes, err := json.Marshal(c)
		if err == nil {
			// Set TTL + Jitter (60 seconds +/- 10 seconds)
			jitter := mathrand.IntN(21) - 10
			ttl := time.Duration(60+jitter) * time.Second

			// Use background context for writing so we don't block client response
			go func() {
				writeCtx, writeCancel := context.WithTimeout(context.Background(), 2*time.Second)
				defer writeCancel()
				_ = r.rdb.Set(writeCtx, key, dataBytes, ttl).Err()
			}()
		}
	}

	return c, cacheStatus, nil
}

// AddComment inserts a new comment.
func (r *Repo) AddComment(author, content string) error {
	if author == "" {
		author = "Anonymous"
	}
	if content == "" {
		return errors.New("comment content cannot be empty")
	}
	_, err := r.db.Exec("INSERT INTO comments (author, content) VALUES (?, ?)", author, content)
	return err
}

// DeleteComment removes a comment from SQLite and evicts it from the Redis cache (Cache Invalidation).
func (r *Repo) DeleteComment(id int64) error {
	// 1. Delete from SQLite
	_, err := r.db.Exec("DELETE FROM comments WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete from SQLite: %w", err)
	}

	// 2. Evict from Redis Cache
	if r.rdb != nil {
		key := fmt.Sprintf("comment:%d", id)
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		if err := r.rdb.Del(ctx, key).Err(); err != nil {
			log.Printf("Warning: Failed to invalidate cache for key %s: %v", key, err)
		} else {
			log.Printf("Successfully invalidated cache for key %s", key)
		}
	}

	return nil
}

func hashPassword(password string) string {
	hash := sha256.Sum256([]byte(password))
	return hex.EncodeToString(hash[:])
}

func generateRandomHex(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := cryptorand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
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
