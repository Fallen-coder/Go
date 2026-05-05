package Models

import (
	"Go/database"
)

type Post struct {
	ID     int
	UserID int
	Title  string
	Body   string
}

type User struct {
	ID   int
	Name string
}

type Comment struct {
	ID      int
	UserID  int
	PostsID int
	Content string
}

func GetUsers() []User {
	// Using database.DB (matching your database/db.go package name)
	rows, err := database.DB.Query("SELECT id, name FROM users")
	if err != nil {
		return nil
	}
	defer rows.Close()
	var users []User
	for rows.Next() {
		var u User
		rows.Scan(&u.ID, &u.Name)
		users = append(users, u)
	}
	return users
}

func GetPosts() []Post {
	rows, err := database.DB.Query("SELECT id, users_id, title, body FROM posts WHERE deleted_at IS NULL ORDER BY id DESC")
	if err != nil {
		return nil
	}
	defer rows.Close()
	var posts []Post
	for rows.Next() {
		var p Post
		rows.Scan(&p.ID, &p.UserID, &p.Title, &p.Body)
		posts = append(posts, p)
	}
	return posts
}

func GetComments(postID int) []Comment {
	rows, err := database.DB.Query("SELECT id, users_id, posts_id, content FROM comments WHERE posts_id = ? AND deleted_at IS NULL", postID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var comments []Comment
	for rows.Next() {
		var c Comment
		rows.Scan(&c.ID, &c.UserID, &c.PostsID, &c.Content)
		comments = append(comments, c)
	}
	return comments
}

// Added these so the Controller can actually save data
func CreatePost(userID int, title string, body string) {
	database.DB.Exec("INSERT INTO posts (users_id, title, body) VALUES (?, ?, ?)", userID, title, body)
}

func CreateComment(postID int, content string) {
	// Hardcoding User 2 for simplicity
	database.DB.Exec("INSERT INTO comments (users_id, posts_id, content) VALUES (2, ?, ?)", postID, content)
}