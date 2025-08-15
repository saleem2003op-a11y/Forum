package post

import (
	"forum/internal/db"
	"forum/internal/models"
	"log"
	"net/http"
	"text/template"
)

func MyPost(w http.ResponseWriter, r *http.Request) {

	userID, err := db.GetUserID(r)
	if err != nil {
		log.Println(err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	rows, err := db.DB.Query(`
			SELECT posts.Post_ID, users.User_Name, posts.Post_Text
			FROM posts
			JOIN users ON posts.User_ID = users.User_ID
			WHERE posts.User_ID = ?
			ORDER BY posts.Post_ID DESC`, userID)
	if err != nil {
		log.Println("Error fetching user posts:", err)
		http.Error(w, "Failed to load posts", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var myposts []models.Post
	for rows.Next() {
		var p models.Post
		if err := rows.Scan(&p.PostID, &p.Username, &p.PostText); err != nil {
			log.Println("Error scanning user post:", err)
			continue
		}
		log.Println("Found post:", p.PostID, p.PostText)

		commentRows, _ := db.DB.Query(`
            SELECT users.User_Name, comments.Comment_Text
            FROM comments
            JOIN users ON comments.User_ID = users.User_ID
            WHERE comments.Post_ID = ?
            ORDER BY comments.Comment_ID ASC`, p.PostID)

		var commentss []models.Comment
		for commentRows.Next() {
			var c models.Comment
			commentRows.Scan(&c.Username, &c.Text)
			commentss = append(commentss, c)
		}
		commentRows.Close()

		p.Comments = commentss
		myposts = append(myposts, p)
	}
	tmpl, err := template.ParseFiles("static/templates/myposts.html")
	if err != nil {
		log.Println("Template parse error:", err)
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}

	if err := tmpl.Execute(w, myposts); err != nil {
		log.Println("Template execute error:", err)
	}

	// Here you can render or return the `posts` as needed
}
