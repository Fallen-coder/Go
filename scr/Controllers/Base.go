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
		http.Error(w, err.Error(), 500)
		return
	}
	tmpl.ExecuteTemplate(w, name, data)
}

func renderLogin(w http.ResponseWriter, filename string, data interface{}) {
	tmpl, _ := template.ParseFiles("scr/View/layout.html", filename)
	tmpl.ExecuteTemplate(w, "layout", data)
}

func getSessionID(r *http.Request) int {
	c, err := r.Cookie("session_id")
	if err != nil {
		return 0
	}
	id, _ := strconv.Atoi(c.Value)
	return id
}