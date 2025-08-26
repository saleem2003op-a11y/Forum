package post

import (
	"forum/internal/db"
	"log"
	"net/http"
	"time"
)

// CreatePost handles both GET (show form) and POST (publish post)
func CreatePost(w http.ResponseWriter, r *http.Request) {

	userID, err := db.GetUserID(r)
	if err != nil {
		log.Println(err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	switch r.Method {

	case http.MethodGet:
		http.ServeFile(w, r, "static/templates/newpost.html")
		return

	case http.MethodPost:
		content := r.FormValue("content")
		if content == "" {
			http.Error(w, "Post content cannot be empty", http.StatusBadRequest)
			return
		}
		category := r.FormValue("category")
		CreatedAt := time.Now()
		_, err = db.DB.Exec(`INSERT INTO posts (Post_Text, Category, User_ID, Created_AT) VALUES (?, ?, ?, ?)`, content, category, userID, CreatedAt)
		if err != nil {
			log.Println("Error inserting post:", err)
			http.Error(w, "Failed to create post", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/home", http.StatusSeeOther)
		return

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}
