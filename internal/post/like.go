package post

import (
	"forum/internal/db"
	"net/http"
	"strconv"
)

func Like(w http.ResponseWriter, r *http.Request) {
	userID, err := db.GetUserID(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	postID, _ := strconv.Atoi(r.FormValue("post_id"))

	db.AddLike(userID, postID)
	http.Redirect(w, r, "/home", http.StatusSeeOther)
}
