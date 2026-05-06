package Controllers

import (
	"Go/scr/Models"
	"golang.org/x/crypto/bcrypt"
	"html/template"
	"net/http"
	"strconv"
)

// LoginHandler manages both showing the form (GET) and processing credentials (POST)
func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		renderLogin(w, "scr/View/login.html", nil)
		return
	}

	// 1. Get form data
	email := r.FormValue("email")
	password := r.FormValue("password")

	// 2. Look up user in database
	user, err := Models.GetUserByEmail(email)
	if err != nil {
		// User not found
		renderLogin(w, "scr/View/login.html", map[string]string{"Error": "Invalid email or password"})
		return
	}

	// 3. Compare hashed password
	// user.Password is the hash from DB, password is the plain text from form
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		renderLogin(w, "scr/View/login.html", map[string]string{"Error": "Invalid email or password"})
		return
	}

	// 4. Create Session Cookie
	cookie := &http.Cookie{
		Name:     "session_id",
		Value:    strconv.Itoa(user.ID),
		Path:     "/",
		HttpOnly: true, // Recommended for security
		MaxAge:   86400, // Cookie lasts for 1 day
	}
	http.SetCookie(w, cookie)

	// 5. Redirect to Home
	// We set HX-Redirect for HTMX and standard Redirect for normal browsers
	w.Header().Set("HX-Redirect", "/")
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// LogoutHandler clears the session cookie and sends user to login
func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	cookie := &http.Cookie{
		Name:   "session_id",
		Value:  "",
		Path:   "/",
		MaxAge: -1, // Deletes the cookie immediately
	}
	http.SetCookie(w, cookie)

	w.Header().Set("HX-Redirect", "/login")
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

// RegisterHandler (Optional: if you want to add registration later)
func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		renderLogin(w, "scr/View/register.html", nil)
		return
	}
	// Add registration logic here calling Models.CreateUser
}

// --- HELPERS ---

// renderLogin is specific for Auth pages to avoid conflicts with the main render function
func renderLogin(w http.ResponseWriter, filename string, data interface{}) {
	tmpl, err := template.ParseFiles("scr/View/layout.html", filename)
	if err != nil {
		http.Error(w, "Template error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	// Make sure your layout.html starts with {{ define "layout" }}
	tmpl.ExecuteTemplate(w, "layout", data)
}

