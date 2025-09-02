package comment

import (
	"forum/internal/db"
	"log"
	"net/http"
	"strconv"
)

// CreateComment handles adding a new comment to a post
func CreateComment(w http.ResponseWriter, r *http.Request) {
	userID, err := db.GetUserID(r)
	if err != nil {
		log.Println(err)
	http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	postID := r.FormValue("post_id")
	commentText := r.FormValue("comment_text")

	if commentText == "" {
		http.Error(w, "Comment cannot be empty", http.StatusBadRequest)
		return
	}

	_, err = db.DB.Exec(`INSERT INTO comments (Comment_Text, Post_ID, User_ID) VALUES (?, ?, ?)`,
		commentText, postID, userID)
	if err != nil {
		log.Println("Error inserting comment:", err)
		http.Error(w, "Failed to create comment", http.StatusInternalServerError)
		return
	}

	// Redirect back to home after posting comment
	http.Redirect(w, r, "/home", http.StatusSeeOther)
}

func Like(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, err := db.GetUserID(r)
	if err != nil || userID <= 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	cidStr := r.FormValue("comment_id")
	cid, err := strconv.Atoi(cidStr)

	    var exists int
    if err := db.DB.QueryRow(`SELECT 1 FROM comments WHERE Comment_ID = ?`, cid).Scan(&exists); err != nil {
        // Not found or real error
        http.Error(w, "Invalid comment_id", http.StatusBadRequest)
        return
    }
	if err != nil || cid <= 0 {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	if err := db.AddCommentLike(userID, cid, true); err != nil {
		log.Println("AddCommentLike error:", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/home", http.StatusSeeOther)
}

func DisLike(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, err := db.GetUserID(r)
	if err != nil || userID <= 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	cidStr := r.FormValue("comment_id")
	cid, err := strconv.Atoi(cidStr)
	if err != nil || cid <= 0 {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	    var exists int
    if err := db.DB.QueryRow(`SELECT 0 FROM comments WHERE Comment_ID = ?`, cid).Scan(&exists); err != nil {
        // Not found or real error
        http.Error(w, "Invalid comment_id", http.StatusBadRequest)
        return
    }


	if err := db.AddCommentLike(userID, cid, false); err != nil {
		log.Println("AddCommentDislike error:", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/home", http.StatusSeeOther)
}
