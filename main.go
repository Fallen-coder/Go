package main

import (
	"database/sql"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"strconv"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

var db *sql.DB

// ---------------- MODELS ----------------

type Post struct {
	ID     int
	UserID int
	Title  string
	Body   string
}

type Comment struct {
	ID      int
	UserID  int
	PostsID int
	Content string
}

type User struct {
	ID   int
	Name string
}

// ---------------- DB INIT ----------------

func initDB() {
	_ = godotenv.Load()

	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	pass := os.Getenv("DB_PASSWORD")
	name := os.Getenv("DB_NAME")

	if host == "" { host = "127.0.0.1" }
	if port == "" { port = "3306" }

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
		user, pass, host, port, name,
	)

	var err error
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}

	if err = db.Ping(); err != nil {
		log.Fatal("DB connection failed: ", err)
	}

	fmt.Println("Connected to MySQL successfully!")
}

// ---------------- DB QUERIES ----------------

func getUsers() []User {
	rows, err := db.Query("SELECT id, name FROM users")
	if err != nil {
		log.Println("Error fetching users:", err)
		return nil
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		rows.Scan(&u.ID, &u.Name)
		users = append(users, u)
	}
	return users
}

func getPosts() []Post {
	rows, err := db.Query(`
		SELECT id, users_id, title, body 
		FROM posts 
		WHERE deleted_at IS NULL 
		ORDER BY id DESC`)
	if err != nil {
		log.Println("Error fetching posts:", err)
		return nil
	}
	defer rows.Close()

	var posts []Post
	for rows.Next() {
		var p Post
		rows.Scan(&p.ID, &p.UserID, &p.Title, &p.Body)
		posts = append(posts, p)
	}
	return posts
}

func getComments(postID int) []Comment {
	rows, err := db.Query(`
		SELECT id, users_id, posts_id, content 
		FROM comments 
		WHERE posts_id = ? AND deleted_at IS NULL`, postID)
	if err != nil {
		log.Println("Error fetching comments:", err)
		return nil
	}
	defer rows.Close()

	var comments []Comment
	for rows.Next() {
		var c Comment
		rows.Scan(&c.ID, &c.UserID, &c.PostsID, &c.Content)
		comments = append(comments, c)
	}
	return comments
}

// ---------------- TEMPLATE ----------------

var tmpl = template.Must(template.New("index").Funcs(template.FuncMap{
	"getComments": getComments,
}).Parse(`
<!DOCTYPE html>
<html>
<head>
	<script src="https://unpkg.com/htmx.org@1.9.10"></script>
	<title>Go HTMX DB</title>
	<style>
		body { font-family: sans-serif; max-width: 800px; margin: auto; padding: 20px; }
		.post-card { border: 1px solid #ccc; padding: 15px; margin: 15px 0; border-radius: 8px; }
		.comment { margin-left: 20px; color: #555; font-size: 0.9em; }
	</style>
</head>
<body>

<h1>Community Posts</h1>

<form hx-post="/posts" hx-target="#posts" hx-on::after-request="this.reset()">
	<select name="users_id" required>
		<option value="">Select User</option>
		{{ range .Users }}
			<option value="{{ .ID }}">{{ .Name }}</option>
		{{ end }}
	</select>
	<input name="title" placeholder="Title" required>
	<input name="body" placeholder="What's on your mind?" required>
	<button type="submit">Post</button>
</form>

<hr>

<div id="posts">
	{{ template "posts" .Posts }}
</div>

</body>
</html>

{{ define "posts" }}
	{{ range . }}
		<div class="post-card" id="post-{{ .ID }}">
			<h3>{{ .Title }}</h3>
			<p>{{ .Body }}</p>
			<small>Posted by User #{{ .UserID }}</small>

			<button hx-delete="/posts/{{ .ID }}" 
			        hx-target="#posts" 
					hx-confirm="Delete this post?">Delete</button>
			<hr>

			<div id="comments-{{ .ID }}">
				{{ template "comments-list" .ID }}
			</div>

			<form hx-post="/comments" hx-target="#comments-{{ .ID }}" hx-on::after-request="this.reset()">
				<input type="hidden" name="posts_id" value="{{ .ID }}">
				<input name="content" placeholder="Write a comment..." required>
				<button>Add</button>
			</form>
		</div>
	{{ end }}
{{ end }}

{{ define "comments-list" }}
	{{ $postID := . }}
	{{ range getComments $postID }}
		<div class="comment">- {{ .Content }}</div>
	{{ else }}
		<div class="comment"><small>No comments yet.</small></div>
	{{ end }}
{{ end }}
`))

// ---------------- HANDLERS ----------------

func index(w http.ResponseWriter, r *http.Request) {
	data := struct {
		Posts []Post
		Users []User
	}{
		Posts: getPosts(),
		Users: getUsers(),
	}
	tmpl.Execute(w, data)
}

func createPost(w http.ResponseWriter, r *http.Request) {
	userID, _ := strconv.Atoi(r.FormValue("users_id"))
	title := r.FormValue("title")
	body := r.FormValue("body")

	_, err := db.Exec("INSERT INTO posts (users_id, title, body) VALUES (?, ?, ?)", userID, title, body)
	if err != nil {
		http.Error(w, "Database error", 500)
		return
	}

	tmpl.ExecuteTemplate(w, "posts", getPosts())
}

func deletePost(w http.ResponseWriter, r *http.Request) {
	// Extracts ID from /posts/123
	idStr := r.URL.Path[len("/posts/"):]
	
	// Use Soft Delete to match your query (WHERE deleted_at IS NULL)
	_, err := db.Exec("UPDATE posts SET deleted_at = NOW() WHERE id = ?", idStr)
	if err != nil {
		http.Error(w, "Delete failed", 500)
		return
	}

	tmpl.ExecuteTemplate(w, "posts", getPosts())
}

func addComment(w http.ResponseWriter, r *http.Request) {
	postID, _ := strconv.Atoi(r.FormValue("posts_id"))
	content := r.FormValue("content")

	// Hardcoding User 2 for now as requested
	_, err := db.Exec("INSERT INTO comments (users_id, posts_id, content) VALUES (2, ?, ?)", postID, content)
	if err != nil {
		http.Error(w, "Comment failed", 500)
		return
	}

	tmpl.ExecuteTemplate(w, "comments-list", postID)
}

// ---------------- MAIN ----------------

func main() {
	initDB()

	http.HandleFunc("/", index)
	http.HandleFunc("/posts", createPost)
	http.HandleFunc("/posts/", deletePost)
	http.HandleFunc("/comments", addComment)

	fmt.Println("Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}