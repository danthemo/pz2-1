package data

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

type User struct {
	Username     string
	PasswordHash string
}

type Comment struct {
	ID        int64
	Author    string
	Content   string
	CreatedAt time.Time
}

type Session struct {
	Username  string
	CSRFToken string
	CreatedAt time.Time
}

type Repo struct {
	db       *sql.DB
	sessions map[string]Session
	mu       sync.RWMutex
}

// NewRepo opens the database, migrates the tables, seeds the default user, and initializes session state.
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
		db:       db,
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
				Content: "Добро пожаловать на практическое занятие №7! Попробуйте войти под учётными данными student / student.",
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

	r.mu.Lock()
	r.sessions[sessionToken] = Session{
		Username:  username,
		CSRFToken: csrfToken,
		CreatedAt: time.Now(),
	}
	r.mu.Unlock()

	return sessionToken, csrfToken, nil
}

// GetSession retrieves session details by token.
func (r *Repo) GetSession(sessionToken string) (Session, bool) {
	r.mu.RLock()
	sess, ok := r.sessions[sessionToken]
	r.mu.RUnlock()
	return sess, ok
}

// DeleteSession destroys a session.
func (r *Repo) DeleteSession(sessionToken string) {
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
		// SQLite might store it as string, try to parse
		c.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAtStr)
		if c.CreatedAt.IsZero() {
			c.CreatedAt, _ = time.Parse(time.RFC3339, createdAtStr)
		}
		comments = append(comments, c)
	}
	return comments, nil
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

func hashPassword(password string) string {
	hash := sha256.Sum256([]byte(password))
	return hex.EncodeToString(hash[:])
}

func generateRandomHex(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}
