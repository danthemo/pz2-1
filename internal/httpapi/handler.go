package httpapi

import (
	"encoding/json"
	"errors"
	"html/template"
	"log"
	"net/http"
	"strconv"

	"example.com/pz9-cache/internal/data"
)

type Handler struct {
	repo       *data.Repo
	instanceID string
}

func NewHandler(repo *data.Repo, instanceID string) *Handler {
	return &Handler{repo: repo, instanceID: instanceID}
}

type TemplateData struct {
	Authenticated bool
	Username      string
	CSRFToken     string
	Comments      []data.Comment
	Error         string
	Success       string
	InstanceID    string
}

// IndexHandler renders the main guestbook page.
func (h *Handler) IndexHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	var username string
	var csrfToken string
	var authenticated bool

	// Check session cookie
	cookie, err := r.Cookie("session_token")
	if err == nil {
		sess, ok := h.repo.GetSession(cookie.Value)
		if ok {
			authenticated = true
			username = sess.Username
			csrfToken = sess.CSRFToken
		} else {
			// Clear invalid cookie
			http.SetCookie(w, &http.Cookie{
				Name:     "session_token",
				Value:    "",
				Path:     "/",
				MaxAge:   -1,
				HttpOnly: true,
				Secure:   true,
				SameSite: http.SameSiteStrictMode,
			})
		}
	}

	comments, err := h.repo.GetComments()
	if err != nil {
		log.Printf("Error fetching comments: %v", err)
	}

	// Parse templates with a custom 'raw' function to bypass HTML escaping
	tmpl, err := template.New("index.html").Funcs(template.FuncMap{
		"raw": func(s string) template.HTML {
			return template.HTML(s)
		},
	}).ParseFiles("templates/index.html")

	if err != nil {
		http.Error(w, "Failed to parse templates: "+err.Error(), http.StatusInternalServerError)
		return
	}

	data := TemplateData{
		Authenticated: authenticated,
		Username:      username,
		CSRFToken:     csrfToken,
		Comments:      comments,
		Error:         r.URL.Query().Get("error"),
		Success:       r.URL.Query().Get("success"),
		InstanceID:    h.instanceID,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = tmpl.Execute(w, data)
}

// LoginHandler processes user login, creates session, and sets secure cookie.
func (h *Handler) LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	username := r.FormValue("username")
	password := r.FormValue("password")

	if h.repo.Authenticate(username, password) {
		sessionToken, _, err := h.repo.CreateSession(username)
		if err != nil {
			http.Redirect(w, r, "/?error=Failed+to+create+session", http.StatusSeeOther)
			return
		}

		// Set SECURE SESSION COOKIE
		http.SetCookie(w, &http.Cookie{
			Name:     "session_token",
			Value:    sessionToken,
			Path:     "/",
			HttpOnly: true,                  // Mitigates XSS cookie stealing
			Secure:   true,                  // Transmitted only over HTTPS
			SameSite: http.SameSiteStrictMode, // Mitigates CSRF
			MaxAge:   3600,                  // 1 hour
		})

		http.Redirect(w, r, "/?success=Successfully+logged+in", http.StatusSeeOther)
	} else {
		http.Redirect(w, r, "/?error=Invalid+username+or+password", http.StatusSeeOther)
	}
}

// LogoutHandler destroys the session and clears the cookie.
func (h *Handler) LogoutHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	cookie, err := r.Cookie("session_token")
	if err == nil {
		h.repo.DeleteSession(cookie.Value)
		http.SetCookie(w, &http.Cookie{
			Name:     "session_token",
			Value:    "",
			Path:     "/",
			MaxAge:   -1,
			HttpOnly: true,
			Secure:   true,
			SameSite: http.SameSiteStrictMode,
		})
	}

	http.Redirect(w, r, "/?success=Logged+out", http.StatusSeeOther)
}

// AddCommentSafeHandler validates session and CSRF token.
func (h *Handler) AddCommentSafeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 1. Authenticate Session
	cookie, err := r.Cookie("session_token")
	if err != nil {
		http.Redirect(w, r, "/?error=Unauthorized", http.StatusSeeOther)
		return
	}

	sess, ok := h.repo.GetSession(cookie.Value)
	if !ok {
		http.Redirect(w, r, "/?error=Session+expired", http.StatusSeeOther)
		return
	}

	// 2. Validate CSRF Token
	submittedCSRF := r.FormValue("csrf_token")
	if submittedCSRF == "" || submittedCSRF != sess.CSRFToken {
		log.Printf("[CSRF BLOCK] Expected: %s, Got: %s", sess.CSRFToken, submittedCSRF)
		w.WriteHeader(http.StatusForbidden)
		// Return a clean error page explaining the block
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`
			<html>
			<body style="font-family: sans-serif; text-align: center; padding-top: 10%;">
				<h1 style="color: red;">403 Forbidden - CSRF Attack Blocked!</h1>
				<p>The CSRF token provided is missing or invalid. Action has been blocked to protect your account.</p>
				<a href="/">Go Back to Board</a>
			</body>
			</html>
		`))
		return
	}

	// 3. Save Comment
	content := r.FormValue("content")
	if err := h.repo.AddComment(sess.Username, content); err != nil {
		http.Redirect(w, r, "/?error="+err.Error(), http.StatusSeeOther)
		return
	}

	http.Redirect(w, r, "/?success=Comment+added+safely", http.StatusSeeOther)
}

// AddCommentUnsafeHandler validates session but bypasses CSRF check.
func (h *Handler) AddCommentUnsafeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 1. Authenticate Session only
	cookie, err := r.Cookie("session_token")
	if err != nil {
		http.Redirect(w, r, "/?error=Unauthorized", http.StatusSeeOther)
		return
	}

	sess, ok := h.repo.GetSession(cookie.Value)
	if !ok {
		http.Redirect(w, r, "/?error=Session+expired", http.StatusSeeOther)
		return
	}

	// 2. SKIP CSRF validation entirely
	log.Println("[CSRF BYPASS] Processing comment post without CSRF validation...")

	// 3. Save Comment
	content := r.FormValue("content")
	if err := h.repo.AddComment(sess.Username, content); err != nil {
		http.Redirect(w, r, "/?error="+err.Error(), http.StatusSeeOther)
		return
	}

	http.Redirect(w, r, "/?success=Comment+added+unsafely+(No+CSRF+protection)", http.StatusSeeOther)
}

// Health checks the status of the server.
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]string{
		"status":      "ok",
		"instance_id": h.instanceID,
	})
}

// GetCommentHandler retrieves a single comment by ID showing cache status.
func (h *Handler) GetCommentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		http.Error(w, "Parameter 'id' is required", http.StatusBadRequest)
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid comment ID format", http.StatusBadRequest)
		return
	}

	c, cacheStatus, err := h.repo.GetCommentByID(id)
	if err != nil {
		if errors.Is(err, data.ErrCommentNotFound) {
			http.Error(w, "Comment not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Set X-Cache response header (HIT, MISS, or FALLBACK)
	w.Header().Set("X-Cache", cacheStatus)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(c)
}

// DeleteCommentHandler deletes a comment and evicts it from the cache.
func (h *Handler) DeleteCommentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 1. Authenticate Session
	cookie, err := r.Cookie("session_token")
	if err != nil {
		http.Redirect(w, r, "/?error=Unauthorized", http.StatusSeeOther)
		return
	}

	sess, ok := h.repo.GetSession(cookie.Value)
	if !ok {
		http.Redirect(w, r, "/?error=Session+expired", http.StatusSeeOther)
		return
	}

	// 2. Validate CSRF Token
	submittedCSRF := r.FormValue("csrf_token")
	if submittedCSRF == "" || submittedCSRF != sess.CSRFToken {
		log.Printf("[CSRF BLOCK on Delete] Expected: %s, Got: %s", sess.CSRFToken, submittedCSRF)
		w.WriteHeader(http.StatusForbidden)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`
			<html>
			<body style="font-family: sans-serif; text-align: center; padding-top: 10%;">
				<h1 style="color: red;">403 Forbidden - CSRF Attack Blocked!</h1>
				<p>CSRF token verification failed on deletion. Action blocked.</p>
				<a href="/">Go Back to Board</a>
			</body>
			</html>
		`))
		return
	}

	// 3. Delete Comment (and invalidate cache)
	idStr := r.FormValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Redirect(w, r, "/?error=Invalid+ID+format", http.StatusSeeOther)
		return
	}

	if err := h.repo.DeleteComment(id); err != nil {
		http.Redirect(w, r, "/?error=Failed+to+delete+comment", http.StatusSeeOther)
		return
	}

	http.Redirect(w, r, "/?success=Comment+deleted+and+cache+invalidated", http.StatusSeeOther)
}
