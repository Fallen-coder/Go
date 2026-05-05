package main

import (
	"database/sql"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/joho/godotenv"
	_ "github.com/go-sql-driver/mysql"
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

	if host == "" {
		host = "127.0.0.1"
	}
	if port == "" {
		port = "3306"
	}

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s",
		user, pass, host, port, name,
	)

	var err error
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}

	if err = db.Ping(); err != nil {
		log.Fatal("DB connection failed:", err)
	}

	fmt.Println("Connected to MySQL")
}

---

# ---------------- REAL DB QUERIES ----------------

func getUsers() []User {
	rows, _ := db.Query("SELECT id, name FROM users")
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
	rows, _ := db.Query(`
		SELECT id, users_id, title, body
		FROM posts
		WHERE deleted_at IS NULL
	`)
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
	rows, _ := db.Query(`
		SELECT id, users_id, posts_id, content
		FROM comments
		WHERE posts_id = ?
		AND deleted_at IS NULL
	`, postID)
	defer rows.Close()

	var comments []Comment

	for rows.Next() {
		var c Comment
		rows.Scan(&c.ID, &c.UserID, &c.PostsID, &c.Content)
		comments = append(comments, c)
	}

	return comments
}

---

# ---------------- TEMPLATE ----------------

var tmpl = template.Must(template.New("index").Funcs(template.FuncMap{
	"getComments": getComments,
}).Parse(`
<!DOCTYPE html>
<html>
<head>
	<script src="https://unpkg.com/htmx.org@1.9.10"></script>
	<title>Go HTMX DB</title>
</head>
<body>

<h1>Posts</h1>

<form hx-post="/posts" hx-target="#posts" hx-swap="innerHTML">

	<select name="users_id" required>
		<option value="">Select User</option>
		{{ range .Users }}
			<option value="{{ .ID }}">{{ .Name }}</option>
		{{ end }}
	</select>

	<input name="title" placeholder="Title" required>
	<input name="body" placeholder="Body" required>

	<button>Add Post</button>
</form>

<hr>

<div id="posts">
	{{ template "posts" .Posts }}
</div>

</body>
</html>

{{ define "posts" }}
	{{ range . }}
		<div style="border:1px solid #ccc; padding:10px; margin:10px;">
			<h3>{{ .Title }}</h3>
			<p>{{ .Body }}</p>
			<small>User ID: {{ .UserID }}</small>

			<form hx-delete="/posts/{{ .ID }}" hx-target="#posts" hx-swap="innerHTML">
				<button>Delete</button>
			</form>

			<hr>

			<div id="comments-{{ .ID }}">
				{{ template "comments" .ID }}
			</div>

			<form hx-post="/comments" hx-target="#comments-{{ .ID }}" hx-swap="innerHTML">
				<input type="hidden" name="posts_id" value="{{ .ID }}">
				<input name="content" placeholder="Comment" required>
				<button>Add</button>
			</form>
		</div>
	{{ end }}
{{ end }}

{{ define "comments" }}
	{{ $postID := . }}
	{{ range getComments $postID }}
		<div style="margin-left:20px;">- {{ .Content }}</div>
	{{ end }}
{{ end }}
`))

---

# ---------------- HANDLERS ----------------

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

	db.Exec(`
		INSERT INTO posts (users_id, title, body, published_at)
		VALUES (?, ?, ?, NOW())
	`, userID, title, body)

	tmpl.ExecuteTemplate(w, "posts", getPosts())
}

func deletePost(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Path[len("/posts/"):]
	db.Exec("DELETE FROM posts WHERE id = ?", id)

	tmpl.ExecuteTemplate(w, "posts", getPosts())
}

func addComment(w http.ResponseWriter, r *http.Request) {
	postID, _ := strconv.Atoi(r.FormValue("posts_id"))
	content := r.FormValue("content")

	db.Exec(`
		INSERT INTO comments (users_id, posts_id, content, published_at)
		VALUES (2, ?, ?, NOW())
	`, postID, content)

	comments := getComments(postID)

	for _, c := range comments {
		fmt.Fprintf(w, `<div style="margin-left:20px;">- %s</div>`, c.Content)
	}
}

---

# ---------------- MAIN ----------------

func main() {
	initDB()

	http.HandleFunc("/", index)
	http.HandleFunc("/posts", createPost)
	http.HandleFunc("/posts/", deletePost)
	http.HandleFunc("/comments", addComment)

	fmt.Println("Server running at http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}