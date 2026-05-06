package Models

import (
	"Go/database"
	"time"
)

type Post struct {
	ID     int
	UserID int
	Title  string
	Body   string
}

func GetPosts() []Post {
	rows, _ := database.DB.Query("SELECT id, users_id, title, body FROM posts WHERE deleted_at IS NULL ORDER BY id DESC")
	defer rows.Close()
	var posts []Post
	for rows.Next() {
		var p Post
		rows.Scan(&p.ID, &p.UserID, &p.Title, &p.Body)
		posts = append(posts, p)
	}
	return posts
}

func CreatePost(userID int, title, body string) {
	database.DB.Exec("INSERT INTO posts (users_id, title, body, published_at) VALUES (?, ?, ?, ?)", userID, title, body, time.Now())
}

func DeletePostSecure(postID string, userID int) {
	database.DB.Exec("UPDATE posts SET deleted_at = NOW() WHERE id = ? AND users_id = ?", postID, userID)
}