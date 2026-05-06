package main

import (
	"Go/database"
	"Go/scr/Controllers"
	"fmt"
	"log"
	"net/http"
)

func main() {
	database.InitDB()

	http.HandleFunc("/", Controllers.IndexHandler)
	http.HandleFunc("/login", Controllers.LoginHandler)
	http.HandleFunc("/register", Controllers.RegisterHandler)
	http.HandleFunc("/logout", Controllers.LogoutHandler)
	http.HandleFunc("/posts", Controllers.CreatePostHandler)
	http.HandleFunc("/posts/", Controllers.PostActionHandler)
	http.HandleFunc("/comments", Controllers.AddCommentHandler)

	fmt.Println("Server: http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}