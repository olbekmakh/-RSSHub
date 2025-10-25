package store

import (
	"database/sql"
	"fmt"
	_ "github.com/lib/pq"
)

// DB — глобальное соединение с базой данных
var DB *sql.DB

// Init инициализирует подключение к PostgreSQL.
// Пример DSN: "postgres://user:password@localhost:5432/frappuccino?sslmode=disable"
func Init(dsn string) error {
	var err error
	DB, err = sql.Open("postgres", dsn)
	if err != nil {
		return fmt.Errorf("ошибка открытия соединения: %w", err)
	}

	// Проверяем соединение
	if err := DB.Ping(); err != nil {
		return fmt.Errorf("не удалось подключиться к БД: %w", err)
	}

	return nil
}

// Close закрывает соединение с БД
func Close() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}

// QueryRow — обёртка над DB.QueryRow
func QueryRow(query string, args ...interface{}) *sql.Row {
	return DB.QueryRow(query, args...)
}

// Query — обёртка над DB.Query
func Query(query string, args ...interface{}) (*sql.Rows, error) {
	return DB.Query(query, args...)
}

// Exec — обёртка над DB.Exec
func Exec(query string, args ...interface{}) (sql.Result, error) {
	return DB.Exec(query, args...)
}
