package Controllers

import (
	"Go/scr/Models"
	"net/http"
	"strconv"
)

func AddCommentHandler(w http.ResponseWriter, r *http.Request) {
	uID := getSessionID(r)
	pID, _ := strconv.Atoi(r.FormValue("posts_id"))
	if uID > 0 {
		Models.CreateComment(pID, uID, r.FormValue("content"))
	}
	render(w, "comments-list", pID)
}