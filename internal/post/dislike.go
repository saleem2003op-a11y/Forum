package post

import (
	"forum/internal/db"
	"forum/internal/errorpage"
	"net/http"
	"strconv"
)

func DisLike(w http.ResponseWriter, r *http.Request) {
	userID, err := db.GetUserID(r)
	if err != nil {
		errorpage.RenderError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	if r.Method != http.MethodPost {
		errorpage.RenderError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
          var exists int

	postID, _ := strconv.Atoi(r.FormValue("post_id"))
		   if err := db.DB.QueryRow(`SELECT 0 FROM posts WHERE Post_ID = ?`, postID).Scan(&exists); err != nil {
        errorpage.RenderError(w, "Invalid post_id", http.StatusBadRequest)
        return
    }

	db.AddDisLike(userID, postID)
	http.Redirect(w, r, "/home", http.StatusSeeOther)
}
