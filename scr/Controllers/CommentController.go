package Controllers

import (
	"Go/scr/Models"
	"net/http"
	"strconv"
)

func AddCommentHandler(w http.ResponseWriter, r *http.Request) {
	pID, _ := strconv.Atoi(r.FormValue("posts_id"))
	uID := getSessionID(r)
	if uID > 0 {
		Models.CreateComment(pID, uID, r.FormValue("content"))
	}
	render(w, "comments-list", pID)
}