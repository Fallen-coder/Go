package Models

import (
	"Go/database"
	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID       int
	Name     string
	Email    string
	Password string
}

func GetUserByEmail(email string) (User, error) {
	var u User
	err := database.DB.QueryRow("SELECT id, name, email, password FROM users WHERE email = ?", email).Scan(&u.ID, &u.Name, &u.Email, &u.Password)
	return u, err
}

func GetUserByID(id int) User {
	var u User
	database.DB.QueryRow("SELECT id, name FROM users WHERE id = ?", id).Scan(&u.ID, &u.Name)
	return u
}

func CreateUser(name, email, password string) error {
	hashed, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	_, err := database.DB.Exec("INSERT INTO users (name, email, password) VALUES (?, ?, ?)", name, email, string(hashed))
	return err
}