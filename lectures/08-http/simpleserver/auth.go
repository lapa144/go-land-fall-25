package simpleserver

import (
	"context"
	"net/http"
	"strings"
)

type User struct {
	Name string
}

type userKey struct{}

func GetUser(ctx context.Context) *User {
	u, _ := ctx.Value(userKey{}).(*User)
	return u
}

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("Authorization")

		if !strings.HasPrefix(token, "Bearer ") {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		// Извлекаем имя пользователя из токена (упрощенно)
		username := strings.TrimPrefix(token, "Bearer ")

		// Создаем пользователя и добавляем в контекст
		user := &User{Name: username}
		ctx := context.WithValue(r.Context(), userKey{}, user)

		// Передаем запрос с обновленным контекстом дальше
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func ProtectedHandler(w http.ResponseWriter, r *http.Request) {
	user := GetUser(r.Context())
	if user == nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	w.Write([]byte("Hello, " + user.Name))
}
