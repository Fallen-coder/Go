package Controllers

import (
	"Go/Models"
	"html/template"
	"net/http"
	"strconv"
)

// Helper to parse templates. 
// Note: Ensure your folder is 'View' (Capital V) to match 'scr/View'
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

	// Call the new model function
	Models.CreatePost(uID, title, body)

	// Return the partial list for HTMX
	render(w, "posts-list", Models.GetPosts())
}

func AddCommentHandler(w http.ResponseWriter, r *http.Request) {
	pID, _ := strconv.Atoi(r.FormValue("posts_id"))
	content := r.FormValue("content")

	// Call the new model function
	Models.CreateComment(pID, content)

	// Return the partial comment list for HTMX
	render(w, "comments-list", pID)
}