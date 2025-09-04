package post

import (
	"forum/internal/db"
	"forum/internal/errorpage"
	"net/http"
	"strconv"
)

func Like(w http.ResponseWriter, r *http.Request) {
	userID, err := db.GetUserID(r)
	if err != nil {
		errorpage.RenderError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	if r.Method != http.MethodPost {
		errorpage.RenderError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	postID, _ := strconv.Atoi(r.FormValue("post_id"))
    var exists int
    if err := db.DB.QueryRow(`SELECT 1 FROM posts WHERE Post_ID = ?`, postID).Scan(&exists); err != nil {

        errorpage.RenderError(w, "Invalid post_id", http.StatusBadRequest)
        return
    }

	db.AddLike(userID, postID)
	
	http.Redirect(w, r, "/home", http.StatusSeeOther)
}
