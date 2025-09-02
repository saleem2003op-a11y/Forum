package post

import (
	"forum/internal/db"
	"net/http"
	"strconv"
)

func DisLike(w http.ResponseWriter, r *http.Request) {
	userID, err := db.GetUserID(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
          var exists int

	postID, _ := strconv.Atoi(r.FormValue("post_id"))
		   if err := db.DB.QueryRow(`SELECT 0 FROM posts WHERE Post_ID = ?`, postID).Scan(&exists); err != nil {
        http.Error(w, "Invalid post_id", http.StatusBadRequest)
        return
    }

	db.AddDisLike(userID, postID)
	http.Redirect(w, r, "/home", http.StatusSeeOther)
}
