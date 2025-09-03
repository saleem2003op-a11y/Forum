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
    var exists int
    if err := db.DB.QueryRow(`SELECT 1 FROM posts WHERE Post_ID = ?`, postID).Scan(&exists); err != nil {
        // Not found or real error
        http.Error(w, "Invalid post_id", http.StatusBadRequest)
        return
    }

	db.AddLike(userID, postID)
	
	http.Redirect(w, r, "/home", http.StatusSeeOther)
}
