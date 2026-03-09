// Request-ID позволяет отслеживать цепочку вызовов между сервисами
// То есть клиент делает запрос в Tasks, оно вызывает Auth и всегда будет один и тот же ID

package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
)

// Тип для ключей контекста, чтобы избежать коллизий
type contextKey string

// RequestIDKey - ключ, по которому RequestID будет храниться в контексте
const RequestIDKey contextKey = "requestID"

// RequestIDMiddleware - middleware для обработки X-Request-ID
func RequestIDMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Пытаемся получить ID из заголовка
		reqID := r.Header.Get("X-Request-ID")
		if reqID == "" {
			// Если нет, то генерируем случайный 16-байтовый
			reqID = generateRequestID()
		}

		// Сохраняем ID в контекст
		ctx := context.WithValue(r.Context(), RequestIDKey, reqID)

		// Добавляем ID в заголовок ответа
		w.Header().Set("X-Request-ID", reqID)

		// Передаём управление следующему обработчику с обновлённым контекстом
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// generateRequsetID создаёт криптостойкий случайный идентификатор
func generateRequestID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "unknown"
	}
	return hex.EncodeToString(b)
}
