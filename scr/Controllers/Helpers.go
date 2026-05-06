package Controllers

import (
	"net/http"
	"strconv"
)

// getLoggedInUserID returns 0 if no session exists, or the User ID if it does.
func getLoggedInUserID(r *http.Request) int {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		return 0
	}
	id, _ := strconv.Atoi(cookie.Value)
	return id
}

