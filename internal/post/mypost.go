package post

import (
	"forum/internal/db"
	"forum/internal/models"
	"forum/internal/utils"
	"html/template"
	"log"
	"net/http"
)

func MyPost(w http.ResponseWriter, r *http.Request) {

	userID, err := db.GetUserID(r)
	if err != nil {
		log.Println("Error getting user ID:", err)
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	const sql = `SELECT p.Post_ID, u.User_Name, p.Post_Text, p.Category, p.Created_At,
		 COALESCE(SUM(CASE WHEN pl.Post_Like = 1 THEN 1 ELSE 0 END), 0)  AS like_count,
		 COALESCE(SUM(CASE WHEN pl.Post_Like = 0 THEN 1 ELSE 0 END), 0)  AS dislike_count
		 FROM posts p
		 JOIN users u ON p.User_ID = u.User_ID
		 LEFT JOIN post_likes pl ON pl.Post_ID = p.Post_ID
		 WHERE p.User_ID = ?
		 GROUP BY p.Post_ID
		 ORDER BY p.Created_At DESC`

	rows, err := db.DB.Query(sql, userID)
	if err != nil {
		log.Println("Error fetching user posts:", err)
		http.Error(w, "Failed to load posts", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var myposts []models.Post
	for rows.Next() {
		var p models.Post
		if err := rows.Scan(&p.PostID, &p.Username, &p.PostText, &p.Category, &p.CreatedAt, &p.LikeCount, &p.DislikeCount); err != nil {
			log.Println("Error scanning user post:", err)
			continue
		}

		
		commentRows, cerr := db.DB.Query(`
			SELECT u.User_Name, c.Comment_Text, c.Created_At
			FROM comments c
			JOIN users u ON c.User_ID = u.User_ID
			WHERE c.Post_ID = ?
			ORDER BY c.Comment_ID ASC`, p.PostID)
		if cerr != nil {
			log.Println("Error fetching comments for post:", p.PostID, cerr)
			myposts = append(myposts, p)
			continue
		}

		var comments []models.Comment
		for commentRows.Next() {
			var c models.Comment
			if err := commentRows.Scan(&c.Username, &c.Text, &c.CreatedAt); err != nil {
				log.Println("Error scanning comment:", err)
				continue
			}
			comments = append(comments, c)
		}
		commentRows.Close()

		p.Comments = comments
		myposts = append(myposts, p)
	}
	if err := rows.Err(); err != nil {
		log.Println("Row iteration error:", err)
	}

	
	tmpl, err := template.New("myposts.html").Funcs(utils.TemplateFuncs).ParseFiles("static/templates/myposts.html")
	if err != nil {
		log.Println("Template parse error:", err)
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}

	if err := tmpl.Execute(w, myposts); err != nil {
		log.Println("Template execute error:", err)
	}
}
