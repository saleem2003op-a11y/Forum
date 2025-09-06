package post

import (
	"fmt"
	"forum/internal/db"
	"forum/internal/errorpage"
	"html/template"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

type PostPageData struct {
	Error string
}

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

var tmpl = template.Must(template.ParseFiles("static/templates/newpost.html"))

func CreatePost(w http.ResponseWriter, r *http.Request) {
	userID, err := db.GetUserID(r)
	if err != nil {
		log.Println(err)
		errorpage.RenderError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	switch r.Method {
	case http.MethodGet:
		tmpl.Execute(w, PostPageData{})
		return

	case http.MethodPost:
		if err := r.ParseForm(); err != nil {
			log.Println("Error parsing form:", err)
			errorpage.RenderError(w, "Bad Request", http.StatusBadRequest)
			return
		}
          fmt.Println(err)
		content := r.FormValue("content")
		content = NormalizeContentKeepParagraphs(content)
		if content == "" {
			tmpl.Execute(w, PostPageData{Error: "Post content cannot be empty"})
			return
		}
		spaces := strings.TrimSpace(content)
		if spaces == "" {
			tmpl.Execute(w, PostPageData{Error: "Post content cannot be  spaces"})
			return
		}
		runes := utf8.RuneCountInString(spaces)

		if runes > 500 {
			tmpl.Execute(w, PostPageData{Error: "Post is too long"})
			return
		}

		categories := r.Form["categories"]
		if len(categories) == 0 {
			errorpage.RenderError(w, "Please select at least one category", http.StatusBadRequest)
			return
		}
		for _, c := range categories {
			c = strings.TrimSpace(strings.ToLower(c)) // normalize
			if !allowedCategories[c] {
				errorpage.RenderError(w, "Invalid category", http.StatusBadRequest)
				return
			}
		}
		CreatedAt := time.Now()

		result, err := db.DB.Exec(`INSERT INTO posts (Post_Text, User_ID, Created_AT) VALUES (?, ?, ?)`,
			content, userID, CreatedAt)
		if err != nil {
			log.Println("Error inserting post:", err)
			errorpage.RenderError(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		postID, err := result.LastInsertId()
		if err != nil {
			log.Println("Error getting last insert ID:", err)
			errorpage.RenderError(w, "Internal Server Error", http.StatusInternalServerError)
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
		errorpage.RenderError(w, "Method Not Allowed", http.StatusMethodNotAllowed)
	}
}

func NormalizeContentKeepParagraphs(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	s = strings.TrimLeftFunc(s, unicode.IsSpace)

	spaceTabs := regexp.MustCompile(`[ \t]+`)
	s = spaceTabs.ReplaceAllString(s, " ")

	trailingOnLine := regexp.MustCompile(`[ \t]+\n`)
	s = trailingOnLine.ReplaceAllString(s, "\n")

	s = strings.TrimRightFunc(s, unicode.IsSpace)
	return s
}
