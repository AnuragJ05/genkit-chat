package db

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

type Config struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
	SSLMode  string
}

func Connect(cfg Config) *sql.DB {

	// create db genkit_chat if not exists
	connStr := fmt.Sprintf("host=%s port=%d user=%s password=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.SSLMode)
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	_, _ = db.Exec("CREATE DATABASE " + cfg.DBName)

	connStr = fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName, cfg.SSLMode)
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	if err := db.Ping(); err != nil {
		log.Fatalf("database ping failed: %v", err)
	}

	createTables(db)
	return db
}

func createTables(db *sql.DB) {
	userTable := `CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		username VARCHAR(50) UNIQUE NOT NULL,
		password VARCHAR(255) NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`

	historyTable := `CREATE TABLE IF NOT EXISTS chat_history (
		id SERIAL PRIMARY KEY,
		user_id INT REFERENCES users(id),
		sender VARCHAR(10) NOT NULL,
		message TEXT NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`

	if _, err := db.Exec(userTable); err != nil {
		log.Fatalf("failed to create users table: %v", err)
	}
	if _, err := db.Exec(historyTable); err != nil {
		log.Fatalf("failed to create chat_history table: %v", err)
	}
}
