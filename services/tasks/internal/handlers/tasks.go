package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"tech-ip-sem2/services/tasks/internal/client"
	"tech-ip-sem2/services/tasks/internal/service"
	"tech-ip-sem2/shared/middleware"
)

type Handler struct {
	store      *service.Store
	authClient *client.Client
}

type taskListItem struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

func New(store *service.Store, authClient *client.Client) *Handler {
	return &Handler{
		store:      store,
		authClient: authClient,
	}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /v1/tasks", h.handleCreate)
	mux.HandleFunc("GET /v1/tasks", h.handleList)
	mux.HandleFunc("GET /v1/tasks/{id}", h.handleGet)
	mux.HandleFunc("PATCH /v1/tasks/{id}", h.handleUpdate)
	mux.HandleFunc("DELETE /v1/tasks/{id}", h.handleDelete)
}

func (h *Handler) handleCreate(w http.ResponseWriter, r *http.Request) {
	if !h.authorize(w, r) {
		return
	}

	var input service.CreateTaskInput
	if err := decodeJSON(r, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid request body",
		})
		return
	}

	task, err := h.store.Create(input)
	if err != nil {
		writeTaskError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, task)
}

func (h *Handler) handleList(w http.ResponseWriter, r *http.Request) {
	if !h.authorize(w, r) {
		return
	}

	tasks := h.store.List()
	response := make([]taskListItem, 0, len(tasks))
	for _, task := range tasks {
		response = append(response, taskListItem{
			ID:    task.ID,
			Title: task.Title,
			Done:  task.Done,
		})
	}

	writeJSON(w, http.StatusOK, response)
}

func (h *Handler) handleGet(w http.ResponseWriter, r *http.Request) {
	if !h.authorize(w, r) {
		return
	}

	task, err := h.store.Get(r.PathValue("id"))
	if err != nil {
		writeTaskError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, task)
}

func (h *Handler) handleUpdate(w http.ResponseWriter, r *http.Request) {
	if !h.authorize(w, r) {
		return
	}

	var input service.UpdateTaskInput
	if err := decodeJSON(r, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid request body",
		})
		return
	}

	task, err := h.store.Update(r.PathValue("id"), input)
	if err != nil {
		writeTaskError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, task)
}

func (h *Handler) handleDelete(w http.ResponseWriter, r *http.Request) {
	if !h.authorize(w, r) {
		return
	}

	if err := h.store.Delete(r.PathValue("id")); err != nil {
		writeTaskError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) authorize(w http.ResponseWriter, r *http.Request) bool {
	err := h.authClient.Verify(
		r.Context(),
		r.Header.Get("Authorization"),
		middleware.GetRequestID(r.Context()),
	)
	if err == nil {
		return true
	}

	switch {
	case errors.Is(err, client.ErrUnauthorized):
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "unauthorized",
		})
	case errors.Is(err, client.ErrForbidden):
		writeJSON(w, http.StatusForbidden, map[string]string{
			"error": "forbidden",
		})
	default:
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{
			"error": "authorization service unavailable",
		})
	}

	return false
}

func writeTaskError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrValidation):
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
	case errors.Is(err, service.ErrNotFound):
		writeJSON(w, http.StatusNotFound, map[string]string{
			"error": "task not found",
		})
	default:
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "internal server error",
		})
	}
}

func decodeJSON(r *http.Request, dst any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	return decoder.Decode(dst)
}

func writeJSON(w http.ResponseWriter, statusCode int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(payload)
}
