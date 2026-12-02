package config

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

var DB *pgxpool.Pool

func ConnectDatabase() error {
	err := godotenv.Load()
	if err != nil {
		return fmt.Errorf("ошибка загрузки .env: %w", err)
	}

	connString := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_SSLMODE"),
	)

	var errDB error

	DB, errDB = pgxpool.New(context.Background(), connString)
	if errDB != nil {
		return fmt.Errorf("ошибка создания подключения: %w", errDB)
	}

	if errDB = DB.Ping(context.Background()); errDB != nil {
		DB.Close()
		return fmt.Errorf("ошибка проверки подключения: %w", errDB)
	}

	return nil
}
