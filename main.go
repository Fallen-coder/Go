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
	http.HandleFunc("/posts", Controllers.CreatePostHandler)
	http.HandleFunc("/posts/", Controllers.PostActionHandler) // The / at the end is vital for delete
	http.HandleFunc("/comments", Controllers.AddCommentHandler)

	fmt.Println("Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}