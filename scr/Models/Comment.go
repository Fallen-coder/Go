package Models

import "Go/database"

type Comment struct {
	ID      int
	UserID  int
	PostsID int
	Content string
}

func GetCommentsByPost(postID int) []Comment {
	rows, _ := database.DB.Query("SELECT id, users_id, posts_id, content FROM comments WHERE posts_id = ? AND deleted_at IS NULL", postID)
	defer rows.Close()
	var comments []Comment
	for rows.Next() {
		var c Comment
		rows.Scan(&c.ID, &c.UserID, &c.PostsID, &c.Content)
		comments = append(comments, c)
	}
	return comments
}

func CreateComment(postID, userID int, content string) {
	database.DB.Exec("INSERT INTO comments (users_id, posts_id, content, published_at) VALUES (?, ?, ?, NOW())", userID, postID, content)
}