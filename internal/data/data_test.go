package data

import (
	"os"
	"testing"
)

func TestNewRepoAndSeed(t *testing.T) {
	dbPath := "test_guestbook.db"
	// Ensure clean start
	_ = os.Remove(dbPath)
	defer func() {
		_ = os.Remove(dbPath)
	}()

	repo, err := NewRepo(dbPath, "")
	if err != nil {
		t.Fatalf("Failed to initialize database: %v", err)
	}
	defer repo.Close()

	// Verify default user 'student' exists and authenticates successfully
	if !repo.Authenticate("student", "student") {
		t.Error("Default user 'student' was not seeded or failed authentication")
	}

	// Verify incorrect password fails authentication
	if repo.Authenticate("student", "wrong_password") {
		t.Error("Authenticated user successfully with incorrect password")
	}

	// Verify non-existent user fails authentication
	if repo.Authenticate("unknown_user", "student") {
		t.Error("Authenticated non-existent user successfully")
	}

	// Verify initial comments are seeded
	comments, err := repo.GetComments()
	if err != nil {
		t.Fatalf("Failed to fetch comments: %v", err)
	}

	if len(comments) == 0 {
		t.Error("Comments table was not seeded with default comments")
	}

	// Verify session and CSRF creation works
	sessionToken, csrfToken, err := repo.CreateSession("student")
	if err != nil {
		t.Fatalf("Failed to create session: %v", err)
	}

	if sessionToken == "" || csrfToken == "" {
		t.Error("Created session tokens cannot be empty")
	}

	sess, ok := repo.GetSession(sessionToken)
	if !ok {
		t.Error("Could not retrieve created session from session store")
	}

	if sess.Username != "student" || sess.CSRFToken != csrfToken {
		t.Error("Retrieved session details do not match generated details")
	}
}
