package home

import (
	"forum/internal/db"
	"forum/internal/models" // ⬅️ Import the shared models
	"html/template"
	"log"
	"net/http"
)

func MainPage(w http.ResponseWriter, r *http.Request) {

	// guest mode chck goes here

	rows, err := db.DB.Query(`
        SELECT posts.Post_ID, users.User_Name, posts.Post_Text
        FROM posts
        JOIN users ON posts.User_ID = users.User_ID
        ORDER BY posts.Post_ID DESC`)
	if err != nil {
		log.Println("Error fetching posts:", err)
		http.Error(w, "Failed to load posts", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var p models.Post
		if err := rows.Scan(&p.PostID, &p.Username, &p.PostText); err != nil {
			log.Println("Error scanning post:", err)
			continue
		}

		commentRows, _ := db.DB.Query(`
            SELECT users.User_Name, comments.Comment_Text
            FROM comments
            JOIN users ON comments.User_ID = users.User_ID
            WHERE comments.Post_ID = ?
            ORDER BY comments.Comment_ID ASC`, p.PostID)

		var comments []models.Comment
		for commentRows.Next() {
			var c models.Comment
			commentRows.Scan(&c.Username, &c.Text)
			comments = append(comments, c)
		}
		commentRows.Close()

		p.Comments = comments
		posts = append(posts, p)
	}

	tmpl, err := template.ParseFiles("static/templates/home.html")
	if err != nil {
		log.Println("Template parse error:", err)
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}

	if err := tmpl.Execute(w, posts); err != nil {
		log.Println("Template execute error:", err)
	}
}
