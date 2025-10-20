package database

import (
	"database/sql"
	"fmt"
	"log"
	"subscriptions/internal/config"

	_ "github.com/lib/pq"
)

// Connect подключается к базе данных PostgreSQL
func Connect(cfg config.DatabaseConfig) (*sql.DB, error) {
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.Name, cfg.SSLMode)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("ошибка подключения к базе данных: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ошибка ping базы данных: %w", err)
	}

	log.Println("Успешное подключение к базе данных PostgreSQL")
	return db, nil
}

// Migrate выполняет миграции базы данных
func Migrate(db *sql.DB) error {
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS subscriptions (
		id SERIAL PRIMARY KEY,
		service_name VARCHAR(255) NOT NULL,
		price INTEGER NOT NULL CHECK (price > 0),
		user_id UUID NOT NULL,
		start_date VARCHAR(7) NOT NULL CHECK (start_date ~ '^[0-9]{2}-[0-9]{4}$'),
		end_date VARCHAR(7) CHECK (end_date IS NULL OR end_date ~ '^[0-9]{2}-[0-9]{4}$'),
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_subscriptions_user_id ON subscriptions(user_id);
	CREATE INDEX IF NOT EXISTS idx_subscriptions_service_name ON subscriptions(service_name);
	CREATE INDEX IF NOT EXISTS idx_subscriptions_start_date ON subscriptions(start_date);
	`

	if _, err := db.Exec(createTableSQL); err != nil {
		return fmt.Errorf("ошибка выполнения миграций: %w", err)
	}

	log.Println("Миграции базы данных выполнены успешно")
	return nil
}
