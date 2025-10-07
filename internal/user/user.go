package user

import (
	"database/sql"
	"errors"

	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID       int
	Username string
	Password string
}

func CreateUser(db *sql.DB, username, password string) error {
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	_, err := db.Exec("INSERT INTO users (username, password) VALUES ($1, $2)", username, string(hash))
	return err
}

func AuthenticateUser(db *sql.DB, username, password string) (int, error) {
	var id int
	var hash string
	err := db.QueryRow("SELECT id, password FROM users WHERE username=$1", username).Scan(&id, &hash)
	if err != nil {
		return 0, err
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		return 0, errors.New("invalid credentials")
	}
	return id, nil
}
