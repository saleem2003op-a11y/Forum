package filter

import (
	"database/sql"
	"forum/internal/db"
	"forum/internal/models"
	"forum/internal/utils"
	"html/template"
	"log"
	"net/http"
)

func FilteredPosts(w http.ResponseWriter, r *http.Request) {

	userID, _ := db.GetUserID(r)
	isGuest := (userID == -1)
	sortBy := r.FormValue("sortby")
	category := r.FormValue("filter_category")

	Sql := `
		SELECT p.Post_ID, u.User_Name, p.Post_Text, p.Category, p.Created_At,
		COALESCE(SUM(CASE WHEN pl.Post_Like = 1 THEN 1 ELSE 0 END), 0)  AS like_count,
		COALESCE(SUM(CASE WHEN pl.Post_Like = 0 THEN 1 ELSE 0 END), 0)  AS dislike_count
		FROM posts p
		JOIN users u ON u.User_ID = p.User_ID
		LEFT JOIN post_likes pl ON pl.Post_ID = p.Post_ID
	`
	var rows *sql.Rows
	var err error

	if category != "" {
		Sql += ` WHERE p.Category = ?`
		Sql += ` GROUP BY p.Post_ID`

		switch sortBy {
		case "oldest":
			Sql += ` ORDER BY p.Created_At ASC`
		case "most_liked":
			Sql += ` ORDER BY like_count DESC`
		case "most_disliked":
			Sql += ` ORDER BY dislike_count DESC`
		case "least_liked":
			Sql += ` ORDER BY like_count ASC`
		case "least_disliked":
			Sql += ` ORDER BY dislike_count ASC`
		default:
			Sql += ` ORDER BY p.Created_At DESC`
		}

		rows, err = db.DB.Query(Sql, category)
		if err != nil {
			log.Println("Error fetching posts:", err)
			http.Error(w, "Failed to load posts", http.StatusInternalServerError)
			return
		}
	} else {
		Sql += ` GROUP BY p.Post_ID`

		switch sortBy {
		case "oldest":
			Sql += ` ORDER BY p.Created_At ASC`
		case "most_liked":
			Sql += ` ORDER BY like_count DESC`
		case "most_disliked":
			Sql += ` ORDER BY dislike_count DESC`
		case "least_liked":
			Sql += ` ORDER BY like_count ASC`
		case "least_disliked":
			Sql += ` ORDER BY dislike_count ASC`
		default:
			Sql += ` ORDER BY p.Created_At DESC`
		}

		rows, err = db.DB.Query(Sql)
		if err != nil {
			log.Println("Error fetching posts:", err)
			http.Error(w, "Failed to load posts", http.StatusInternalServerError)
			return
		}
	}

	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var p models.Post
		if err := rows.Scan(&p.PostID, &p.Username, &p.PostText, &p.Category, &p.CreatedAt, &p.LikeCount, &p.DislikeCount); err != nil {
			log.Println("Error scanning post:", err)
			continue
		}

		commentRows, cerr := db.DB.Query(`
			SELECT u.User_Name, c.Comment_Text, c.Created_At
			FROM comments c
			JOIN users u ON c.User_ID = u.User_ID
			WHERE c.Post_ID = ?
			ORDER BY c.Comment_ID ASC`, p.PostID)
		if cerr != nil {
			log.Println("Error fetching comments:", cerr)
			posts = append(posts, p)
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
		posts = append(posts, p)
	}

	if err := rows.Err(); err != nil {
		log.Println("Row iteration error:", err)
	}

	data := models.HomePageData{
		Posts:   posts,
		IsGuest: isGuest,
	}

	tmpl, err := template.New("filteredposts.html").Funcs(utils.TemplateFuncs).ParseFiles("static/templates/filteredposts.html")
	if err != nil {
		log.Println("Template parse error:", err)
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}

	if err := tmpl.Execute(w, data); err != nil {
		log.Println("Template execute error:", err)
	}
}
