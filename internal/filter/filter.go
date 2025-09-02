package filter

import (
	"database/sql"
	"forum/internal/db"
	"forum/internal/models"
	"forum/internal/utils"
	"html/template"
	"log"
	"net/http"
	"strings"
)

func FilteredPosts(w http.ResponseWriter, r *http.Request) {
	userID, _ := db.GetUserID(r)
	isGuest := (userID == -1)
	sortBy := r.FormValue("sortby")

	if err := r.ParseForm(); err != nil {
		log.Println("Error parsing form:", err)
		http.Error(w, "Failed to parse form", http.StatusBadRequest)
		return
	}
	categories := r.Form["categories"]

	Sql := `
    SELECT p.Post_ID, u.User_Name, p.Post_Text, p.Created_At,
    COALESCE(pl.like_count, 0)    AS like_count,
    COALESCE(pl.dislike_count, 0) AS dislike_count,
    GROUP_CONCAT(DISTINCT all_cats.Category_Name) AS categories
	FROM posts p
	JOIN users u ON u.User_ID = p.User_ID
	LEFT JOIN (
    	SELECT 
        	Post_ID,
        	SUM(CASE WHEN Post_Like = 1 THEN 1 ELSE 0 END) AS like_count,
        	SUM(CASE WHEN Post_Like = 0 THEN 1 ELSE 0 END) AS dislike_count
    	FROM post_likes
    	GROUP BY Post_ID
	) pl ON pl.Post_ID = p.Post_ID
	LEFT JOIN post_categories pc ON pc.Post_ID = p.Post_ID
	LEFT JOIN categories all_cats ON all_cats.Category_ID = pc.Category_ID
	`

	var rows *sql.Rows
	var err error
	var args []interface{}

	if len(categories) > 0 {
		placeholders := make([]string, len(categories))
		for i := range categories {
			placeholders[i] = "?"
			args = append(args, categories[i])
		}

		Sql += ` WHERE EXISTS (
            SELECT 1
            FROM post_categories pc2
            JOIN categories filter_cats ON filter_cats.Category_ID = pc2.Category_ID
            WHERE pc2.Post_ID = p.Post_ID
            AND filter_cats.Category_Name IN (` + strings.Join(placeholders, ", ") + `)
        )`
	}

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

	if len(args) > 0 {
		rows, err = db.DB.Query(Sql, args...)
	} else {
		rows, err = db.DB.Query(Sql)
	}
	if err != nil {
		log.Println("Error executing query:", err)
		http.Error(w, "Failed to retrieve posts", http.StatusInternalServerError)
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
			ORDER BY c.Comment_ID ASC`, p.PostID)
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
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}

	if err := tmpl.Execute(w, data); err != nil {
		log.Println("Template execute error:", err)
	}
}
