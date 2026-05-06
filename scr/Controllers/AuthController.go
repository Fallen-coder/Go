package Controllers

import (
	"Go/scr/Models"
	"golang.org/x/crypto/bcrypt"
	"net/http"
	"strconv"
)

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		renderLogin(w, "scr/View/login.html", nil)
		return
	}
	user, err := Models.GetUserByEmail(r.FormValue("email"))
	if err != nil || bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(r.FormValue("password"))) != nil {
		renderLogin(w, "scr/View/login.html", map[string]string{"Error": "Invalid Credentials"})
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "session_id", Value: strconv.Itoa(user.ID), Path: "/", HttpOnly: true})
	w.Header().Set("HX-Redirect", "/")
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
func RegisterHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method == http.MethodGet {
        // Just show the page, no session check needed
        renderLogin(w, "scr/View/register.html", nil)
        return
    }

    // Process the registration
    name := r.FormValue("name")
    email := r.FormValue("email")
    pass := r.FormValue("password")

    err := Models.CreateUser(name, email, pass)
    if err != nil {
        renderLogin(w, "scr/View/register.html", map[string]string{"Error": "User already exists"})
        return
    }

    // Use HX-Redirect so HTMX knows to swap the whole page to the login screen
    w.Header().Set("HX-Redirect", "/login")
    http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{Name: "session_id", Value: "", Path: "/", MaxAge: -1})
	w.Header().Set("HX-Redirect", "/login")
}