package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// RegisterUserRoutes регистрирует роуты, связанные с пользователями.
// Тут мы передаём *pgx.Conn для прямых запросов к БД.
func RegisterUserRoutes(r *mux.Router, conn *pgx.Conn) {
	r.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		// Контекст с таймаутом для запроса
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		rows, err := conn.Query(ctx, "SELECT id, name FROM users")
		if err != nil {
			http.Error(w, "db query error: "+err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var users []User
		for rows.Next() {
			var u User
			if err := rows.Scan(&u.ID, &u.Name); err != nil {
				http.Error(w, "scan error: "+err.Error(), http.StatusInternalServerError)
				return
			}
			users = append(users, u)
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(users)
	}).Methods("GET")

	// пример простого healthcheck
	r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		// можно использовать Ping если нужно:
		_ = conn.Ping(ctx)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	}).Methods("GET")
}
