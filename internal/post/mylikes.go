package post

import (
	"forum/internal/db"
	"forum/internal/errorpage"
	"forum/internal/models"
	"forum/internal/utils"
	"html/template"
	"log"
	"net/http"
)

func MyLikes(w http.ResponseWriter, r *http.Request) {
	userID, err := db.GetUserID(r)
	if err != nil {
		log.Println("Error getting user ID:", err)
		errorpage.RenderError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	const sql = `SELECT p.Post_ID, u.User_Name, p.Post_Text, p.Created_At,
		COALESCE(SUM(CASE WHEN pl.Post_Like = 1 THEN 1 ELSE 0 END), 0)  AS like_count,
		COALESCE(SUM(CASE WHEN pl.Post_Like = 0 THEN 1 ELSE 0 END), 0)  AS dislike_count
	FROM posts p
	JOIN users u ON p.User_ID = u.User_ID
	INNER JOIN post_likes plU ON plU.Post_ID = p.Post_ID AND plU.User_ID = ? AND plU.Post_Like = 1
	LEFT JOIN post_likes pl ON pl.Post_ID = p.Post_ID
	GROUP BY p.Post_ID
	ORDER BY p.Created_At DESC`

	rows, err := db.DB.Query(sql, userID)
	if err != nil {
		log.Println("Error fetching liked posts:", err)
		errorpage.RenderError(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var likedPosts []models.Post
	for rows.Next() {
		var p models.Post
		if err := rows.Scan(&p.PostID, &p.Username, &p.PostText, &p.CreatedAt, &p.LikeCount, &p.DislikeCount); err != nil {
			log.Println("Error scanning liked post:", err)
			continue
		}

		commentRows, cerr := db.DB.Query(`
			SELECT c.Comment_ID, u.User_Name, c.Comment_Text, c.Created_At
			FROM comments c
			JOIN users u ON c.User_ID = u.User_ID
			WHERE c.Post_ID = ?
			ORDER BY c.Comment_ID ASC`, p.PostID)
		if cerr != nil {
			log.Println("Error fetching comments for post:", p.PostID, cerr)
			likedPosts = append(likedPosts, p)
			continue
		}

		var comments []models.Comment
		for commentRows.Next() {
			var c models.Comment
			if err := commentRows.Scan(&c.CommentID, &c.Username, &c.Text, &c.CreatedAt); err != nil {
				log.Println("Error scanning comment:", err)
				continue
			}

			if n, err := db.CountCommentLikes(c.CommentID); err == nil {
				c.LikeCount = n
			} else {
				log.Println("CountCommentLikes error:", err)
			}
			if n, err := db.CountCommentDislikes(c.CommentID); err == nil {
				c.DislikeCount = n
			} else {
				log.Println("CountCommentDislikes error:", err)
			}

			comments = append(comments, c)
		}
		commentRows.Close()

		p.Comments = comments
		likedPosts = append(likedPosts, p)
	}
	if err := rows.Err(); err != nil {
		log.Println("Row iteration error:", err)
	}

	tmpl, err := template.New("mylikes.html").Funcs(utils.TemplateFuncs).ParseFiles("static/templates/mylikes.html")
	if err != nil {
		log.Println("Template parse error:", err)
		errorpage.RenderError(w, "Template parse error", http.StatusInternalServerError)
		return
	}

	if err := tmpl.Execute(w, likedPosts); err != nil {
		log.Println("Template execute error:", err)
	}
}
