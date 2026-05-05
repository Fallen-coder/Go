package main

import (
	"fmt"
	"Go/database"
	"Go/scr/Controllers"
	"log"
	"net/http"
)

func main() {
	database.InitDB()

	http.HandleFunc("/", Controllers.IndexHandler)
	http.HandleFunc("/posts", Controllers.CreatePostHandler)
	http.HandleFunc("/comments", Controllers.AddCommentHandler)

	fmt.Println("Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}