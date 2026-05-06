package Controllers

import (
	"Go/scr/Models"
	"net/http"
)

func IndexHandler(w http.ResponseWriter, r *http.Request) {
    uID := getSessionID(r)

    // If NOT logged in, redirect to login page
    if uID == 0 {
        http.Redirect(w, r, "/login", http.StatusSeeOther)
        return
    }

    data := struct {
        Posts []Models.Post
        User  Models.User
    }{
        Posts: Models.GetPosts(),
        User:  Models.GetUserByID(uID),
    }
    render(w, "layout", data) // This uses index.html for the feed
}

func CreatePostHandler(w http.ResponseWriter, r *http.Request) {
	uID := getSessionID(r)
	if uID > 0 {
		Models.CreatePost(uID, r.FormValue("title"), r.FormValue("body"))
	}
	render(w, "posts-list", Models.GetPosts())
}

func PostActionHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Path[len("/posts/"):]
	if r.Method == "DELETE" {
		Models.DeletePost(id)
		render(w, "posts-list", Models.GetPosts())
	}
}