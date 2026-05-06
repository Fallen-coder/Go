package main

import (
	"Go/database"
	"Go/scr/Controllers"
	"net/http"
)

func main() {
	database.InitDB()

	http.HandleFunc("/", Controllers.IndexHandler)
	http.HandleFunc("/login", Controllers.LoginHandler)
	http.HandleFunc("/logout", Controllers.LogoutHandler)
	http.HandleFunc("/posts", Controllers.CreatePostHandler)
	http.HandleFunc("/posts/", Controllers.PostActionHandler)
	http.HandleFunc("/comments", Controllers.AddCommentHandler)

	http.ListenAndServe(":8080", nil)
}