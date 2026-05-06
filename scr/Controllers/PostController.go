package Controllers

import (
	"Go/scr/Models"
	"net/http"
)

func IndexHandler(w http.ResponseWriter, r *http.Request) {
	uID := getSessionID(r)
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
	render(w, "layout", data)
}

func CreatePostHandler(w http.ResponseWriter, r *http.Request) {
	uID := getSessionID(r)
	if uID > 0 {
		Models.CreatePost(uID, r.FormValue("title"), r.FormValue("body"))
	}
	// Return updated list to HTMX
	data := struct {
		Posts []Models.Post
		User  Models.User
	}{
		Posts: Models.GetPosts(),
		User:  Models.GetUserByID(uID),
	}
	render(w, "posts-list", data)
}

func PostActionHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Path[len("/posts/"):]
	uID := getSessionID(r)
	if r.Method == "DELETE" && uID > 0 {
		Models.DeletePostSecure(id, uID)
		data := struct {
			Posts []Models.Post
			User  Models.User
		}{
			Posts: Models.GetPosts(),
			User:  Models.GetUserByID(uID),
		}
		render(w, "posts-list", data)
	}
}