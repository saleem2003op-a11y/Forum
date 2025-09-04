package comment

import (
	"forum/internal/db"
	"forum/internal/errorpage"
	"log"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"
)

// CreateComment handles adding a new comment to a post
func CreateComment(w http.ResponseWriter, r *http.Request) {
	userID, err := db.GetUserID(r)
	if err != nil {
		log.Println(err)
		errorpage.RenderError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	if r.Method != http.MethodPost {
		errorpage.RenderError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	postID := r.FormValue("post_id")
	commentText := r.FormValue("comment_text")

	if commentText == "" {
		errorpage.RenderError(w, "Comment cannot be empty", http.StatusBadRequest)
		return
	}
	spaces := strings.TrimSpace(commentText)
	if spaces == "" {
			errorpage.RenderError(w, "Post content cannot be  spaces", http.StatusBadRequest)
return
	}
	runes := utf8.RuneCountInString(spaces)
	if runes > 400 {
			errorpage.RenderError(w, "Comment is too long", http.StatusBadRequest)
    return
	}
	 var exists int
    if err := db.DB.QueryRow(`SELECT 1 FROM posts WHERE Post_ID = ?`, postID).Scan(&exists); err != nil {

        errorpage.RenderError(w, "Invalid post_id", http.StatusBadRequest)
        return
    }
	_, err = db.DB.Exec(`INSERT INTO comments (Comment_Text, Post_ID, User_ID) VALUES (?, ?, ?)`,
		commentText, postID, userID)
	if err != nil {
		log.Println("Error inserting comment:", err)
		errorpage.RenderError(w, "Failed to create comment", http.StatusInternalServerError)
		return
	}

	// Redirect back to home after posting comment
	http.Redirect(w, r, "/home", http.StatusSeeOther)
}

func Like(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		errorpage.RenderError(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, err := db.GetUserID(r)
	if err != nil || userID <= 0 {
		errorpage.RenderError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	cidStr := r.FormValue("comment_id")
	cid, err := strconv.Atoi(cidStr)

	var exists int
	if err := db.DB.QueryRow(`SELECT 1 FROM comments WHERE Comment_ID = ?`, cid).Scan(&exists); err != nil {
		errorpage.RenderError(w, "Invalid comment_id", http.StatusBadRequest)
		return
	}
	if err != nil || cid <= 0 {
		errorpage.RenderError(w, "Bad request", http.StatusBadRequest)
		return
	}

	if err := db.AddCommentLike(userID, cid, true); err != nil {
		log.Println("AddCommentLike error:", err)
		errorpage.RenderError(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/home", http.StatusSeeOther)
}

func DisLike(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		errorpage.RenderError(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, err := db.GetUserID(r)
	if err != nil || userID <= 0 {
		errorpage.RenderError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	cidStr := r.FormValue("comment_id")
	cid, err := strconv.Atoi(cidStr)
	if err != nil || cid <= 0 {
		errorpage.RenderError(w, "Bad request", http.StatusBadRequest)
		return
	}

	var exists int
	if err := db.DB.QueryRow(`SELECT 0 FROM comments WHERE Comment_ID = ?`, cid).Scan(&exists); err != nil {
		errorpage.RenderError(w, "Invalid comment_id", http.StatusBadRequest)
		return
	}

	if err := db.AddCommentLike(userID, cid, false); err != nil {
		log.Println("AddCommentDislike error:", err)
		errorpage.RenderError(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/home", http.StatusSeeOther)
}
