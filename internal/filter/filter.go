package filter

import (
	"database/sql"
	"forum/internal/db"
	"forum/internal/errorpage"
	"forum/internal/models"
	"forum/internal/utils"
	"html/template"
	"log"
	"net/http"
	"strings"
)

var allowedCategories = map[string]bool{
	"general":              true,
	"network-security":     true,
	"application-security": true,
	"penetration-testing":  true,
	"malware-analysis":     true,
	"cryptography":         true,
	"incident-response":    true,
	"forensics":            true,
	"threat-intel":         true,
	"compliance":           true,
	"career":               true,
}

var AllowedSortBy = map[string]bool{
	"oldest":        true,
	"most_liked":   true,
	"most_disliked": true,
	"least_liked":  true,
	"least_disliked": true,
	"newest":       true,
}


func FilteredPosts(w http.ResponseWriter, r *http.Request) {
	userID, _ := db.GetUserID(r)
	isGuest := (userID == -1)
	

	

	if err := r.ParseForm(); err != nil {
		log.Println("Error parsing form:", err)
		errorpage.RenderError(w, "Failed to parse form", http.StatusBadRequest)

		return
	}
	categories := r.Form["categories"]
	sortBy := r.Form["sortby"]

	for !AllowedSortBy[sortBy[0]] {
		errorpage.RenderError(w, "Invalid sort option", http.StatusBadRequest)
		return
	}
	if len(sortBy) > 1 {
		errorpage.RenderError(w, "Invalid sort option", http.StatusBadRequest)
		return
	}

	var postIDs []int
	var CatArgs []interface{}

	if len(categories) > 0 {
		placeholders := make([]string, len(categories))
		for i := range categories {
			placeholders[i] = "?"
			CatArgs = append(CatArgs, categories[i])
		}

		for _, c := range categories {
			c = strings.TrimSpace(strings.ToLower(c)) // normalize
			if !allowedCategories[c] {
				errorpage.RenderError(w, "Invalid category", http.StatusBadRequest)
				return
			}
		}

		filterSQL := `
			SELECT DISTINCT p.Post_ID
			FROM posts p
			JOIN post_categories pc ON pc.Post_ID = p.Post_ID
			JOIN categories c ON c.Category_ID = pc.Category_ID
			WHERE c.Category_Name IN (` + strings.Join(placeholders, ", ") + `)
		`

		idRows, err := db.DB.Query(filterSQL, CatArgs...)
		if err != nil {
			log.Println("Error fetching filtered post IDs:", err)
			errorpage.RenderError(w, "Failed to filter posts", http.StatusInternalServerError)

			return
		}
		defer idRows.Close()

		for idRows.Next() {
			var postID int
			if err := idRows.Scan(&postID); err != nil {
				log.Println("Error scanning post ID:", err)
				continue
			}
			postIDs = append(postIDs, postID)
		}
		idRows.Close()
	}

	var PostIDsArgs []interface{}
	Sql := `
		SELECT p.Post_ID, u.User_Name, p.Post_Text, p.Created_At,
		COALESCE(SUM(CASE WHEN pl.Post_Like = 1 THEN 1 ELSE 0 END), 0) AS like_count,
		COALESCE(SUM(CASE WHEN pl.Post_Like = 0 THEN 1 ELSE 0 END), 0) AS dislike_count,
		GROUP_CONCAT(DISTINCT c.Category_Name) as categories
		FROM posts p
		JOIN users u ON u.User_ID = p.User_ID
		LEFT JOIN post_likes pl ON pl.Post_ID = p.Post_ID
		LEFT JOIN post_categories pc ON pc.Post_ID = p.Post_ID
		LEFT JOIN categories c ON c.Category_ID = pc.Category_ID
	`

	if len(postIDs) > 0 {
		placeholders := make([]string, len(postIDs))
		for i := range postIDs {
			placeholders[i] = "?"
			PostIDsArgs = append(PostIDsArgs, postIDs[i])
		}
		Sql += ` WHERE p.Post_ID IN (` + strings.Join(placeholders, ", ") + `)`
	}

	Sql += ` GROUP BY p.Post_ID`

	switch sortBy[0] {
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

	// Execute the main query
	var rows *sql.Rows
	var err error
	if len(postIDs) > 0 {
		rows, err = db.DB.Query(Sql, PostIDsArgs...)
	} else {
		rows, err = db.DB.Query(Sql)
	}

	if err != nil {
		log.Println("Error executing query:", err)
			errorpage.RenderError(w, "Failed to filter posts", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var p models.Post
		var categoriesString string
		if err := rows.Scan(&p.PostID, &p.Username, &p.PostText, &p.CreatedAt,
			&p.LikeCount, &p.DislikeCount, &categoriesString); err != nil {
			log.Println("Error scanning post:", err)
			continue
		}

		if categoriesString != "" {
			p.Categories = strings.Split(categoriesString, ",")
			for i, cat := range p.Categories {
				p.Categories[i] = strings.TrimSpace(cat)
			}
		} else {
			p.Categories = []string{}
		}

		commentRows, cerr := db.DB.Query(`
			SELECT c.Comment_ID, u.User_Name, c.Comment_Text, c.Created_At
			FROM comments c
			JOIN users u ON c.User_ID = u.User_ID
			WHERE c.Post_ID = ?
			ORDER BY c.Created_At DESC`, p.PostID)
		if cerr != nil {
			log.Println("Error fetching comments:", cerr)
			posts = append(posts, p)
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
			errorpage.RenderError(w, "Template parse error:", http.StatusInternalServerError)
		return
	}

	if err := tmpl.Execute(w, data); err != nil {
		log.Println("Template execute error:", err)
	}
}
