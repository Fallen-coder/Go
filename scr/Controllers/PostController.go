package Controllers

import (
	"Go/scr/Models"
	"html/template"
	"net/http"
	"strconv"
)

func render(w http.ResponseWriter, name string, data interface{}) {
	tmpl, err := template.New("layout").Funcs(template.FuncMap{
		"getComments": Models.GetComments,
	}).ParseFiles("scr/View/layout.html", "scr/View/index.html")

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	tmpl.ExecuteTemplate(w, name, data)
}

func IndexHandler(w http.ResponseWriter, r *http.Request) {
	data := struct {
		Posts []Models.Post
		Users []Models.User
	}{
		Posts: Models.GetPosts(),
		Users: Models.GetUsers(),
	}
	render(w, "layout", data)
}

func CreatePostHandler(w http.ResponseWriter, r *http.Request) {
	uID, _ := strconv.Atoi(r.FormValue("users_id"))
	title := r.FormValue("title")
	body := r.FormValue("body")

	Models.CreatePost(uID, title, body)
	render(w, "posts-list", Models.GetPosts())
}

func AddCommentHandler(w http.ResponseWriter, r *http.Request) {
	pID, _ := strconv.Atoi(r.FormValue("posts_id"))
	content := r.FormValue("content")

	Models.CreateComment(pID, content)
	render(w, "comments-list", pID)
}

func PostActionHandler(w http.ResponseWriter, r *http.Request) {
    // 1. Get the ID from the URL (e.g., /posts/5)
    idStr := r.URL.Path[len("/posts/"):]

    // 2. Check if the request is a DELETE method
    if r.Method == http.MethodDelete {
        Models.DeletePost(idStr)

        // 3. Re-render the posts-list so the deleted post disappears
        render(w, "posts-list", Models.GetPosts())
    }

}