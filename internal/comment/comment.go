package comment

import (
	"forum/internal/db"
	"log"
	"net/http"
)

// CreateComment handles adding a new comment to a post
func CreateComment(w http.ResponseWriter, r *http.Request) {
	userID, err := db.GetUserID(r)
	if err != nil {
		log.Println(err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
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
