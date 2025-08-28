package post

import (
	"forum/internal/db"
	"log"
	"net/http"
	"time"
)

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
		if err := r.ParseForm(); err != nil {
			log.Println("Error parsing form:", err)
			http.Error(w, "Failed to parse form", http.StatusBadRequest)
			return
		}

		content := r.FormValue("content")
		if content == "" {
			http.Error(w, "Post content cannot be empty", http.StatusBadRequest)
			return
		}
		
		categories := r.Form["categories"] 
		if len(categories) == 0 {
			http.Error(w, "Please select at least one category", http.StatusBadRequest)
			return
		}
		
		CreatedAt := time.Now()
		
		result, err := db.DB.Exec(`INSERT INTO posts (Post_Text, User_ID, Created_AT) VALUES (?, ?, ?)`, 
			content, userID, CreatedAt)
		if err != nil {
			log.Println("Error inserting post:", err)
			http.Error(w, "Failed to create post", http.StatusInternalServerError)
			return
		}
		
		postID, err := result.LastInsertId()
		if err != nil {
			log.Println("Error getting last insert ID:", err)
			http.Error(w, "Failed to create post", http.StatusInternalServerError)
			return
		}
		
		for _, category := range categories {
			var categoryID int64
			err := db.DB.QueryRow(`INSERT OR IGNORE INTO categories (Category_Name) VALUES (?) RETURNING Category_ID`, category).Scan(&categoryID)
			if err != nil {
				err = db.DB.QueryRow(`SELECT Category_ID FROM categories WHERE Category_Name = ?`, category).Scan(&categoryID)
				if err != nil {
					log.Println("Error getting category ID:", err)
					continue
				}
			}
			
			_, err = db.DB.Exec(`INSERT INTO post_categories (Post_ID, Category_ID) VALUES (?, ?)`, postID, categoryID)
			if err != nil {
				log.Println("Error linking category:", err)
			}
		}
		
		http.Redirect(w, r, "/home", http.StatusSeeOther)
		return

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}