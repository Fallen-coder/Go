package Models

import (
	"Go/database"
	"log"
	"time"
)

type Post struct {
	ID     int
	UserID int
	Title  string
	Body   string
}


func GetUsers() []User {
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

func CreatePost(userID int, title string, body string) {
    // Add time.Now() to the arguments
    _, err := database.DB.Exec(
        "INSERT INTO posts (users_id, title, body, published_at) VALUES (?, ?, ?, ?)",
        userID, title, body, time.Now(),
    )
    if err != nil {
        log.Println("CreatePost Error:", err)
    }
}

func CreateComment(postID int, content string) {
    // 1. Import "time" at the top of your file if it's not there
    // 2. Add published_at to the columns and time.Now() to the values
    _, err := database.DB.Exec(
        "INSERT INTO comments (users_id, posts_id, content, published_at) VALUES (2, ?, ?, ?)",
        postID, content, time.Now(),
    )
    if err != nil {
        log.Println("CreateComment DB Error:", err)
    }
}

func DeletePost(id string) {
	_, err := database.DB.Exec("UPDATE posts SET deleted_at = NOW() WHERE id = ?", id)
	if err != nil {
		log.Println("Delete Error:", err)
	}
}