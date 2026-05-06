package Models

import (
	"Go/database"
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
	database.DB.QueryRow("SELECT id, name, email FROM users WHERE id = ?", id).Scan(&u.ID, &u.Name, &u.Email)
	return u
}

func GetAllUsers() []User {
	rows, _ := database.DB.Query("SELECT id, name FROM users")
	defer rows.Close()
	var users []User
	for rows.Next() {
		var u User
		rows.Scan(&u.ID, &u.Name)
		users = append(users, u)
	}
	return users
}