package db

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
)

// ConnectPostgres подключается к PostgreSQL и возвращает *pgx.Conn.
// Caller обязан закрыть соединение вызовом conn.Close(ctx).
func ConnectPostgres() (*pgx.Conn, error) {
	// Формируем URL из env-переменных (загружаются godotenv в app)
	url := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
	)

	// Контекст с таймаутом подключения
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		return nil, err
	}

	// Пробный пинг (опционально)
	if err := conn.Ping(ctx); err != nil {
		// если ping упал, закрываем и возвращаем ошибку
		_ = conn.Close(context.Background())
		return nil, err
	}

	return conn, nil
}
