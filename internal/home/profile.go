package home

import (
	"forum/internal/db"
	"forum/internal/errorpage"
	"forum/internal/models"
	"html/template"
	"log"
	"net/http"
)

func Profile(w http.ResponseWriter, r *http.Request) {
    userID, err := db.GetUserID(r)
    if err != nil {
        log.Println(err)
		errorpage.RenderError(w, "Unauthorized", http.StatusUnauthorized)
        return
    }

    var p models.ProfileData

    // Basic identity (keep as you had)
    err = db.DB.QueryRow(`
        SELECT User_Name, Email, IFNULL(First_Name,''), IFNULL(Last_Name,'')
        FROM users
        WHERE User_ID = ?`,
        userID,
    ).Scan(&p.Username, &p.Email, &p.FirstName, &p.LastName)
    if err != nil {
        log.Println("Profile query error:", err)
		errorpage.RenderError(w, "Internal Server Error", http.StatusInternalServerError)
        return
    }

    // Just the 3 counters you asked for:
    err = db.DB.QueryRow(`
        SELECT
          (SELECT COUNT(*) FROM posts    WHERE User_ID = ?) AS my_posts,
          (SELECT COUNT(*) FROM post_likes    WHERE User_ID = ? AND Post_Like = 1),
          (SELECT COUNT(*) FROM comments WHERE User_ID = ?) AS my_comments
        `,
        userID, userID, userID, userID,
    ).Scan(&p.MyPosts, &p.MyLikesGiven, &p.MyComments)
    if err != nil {
        log.Println("Profile counts query error:", err)
		errorpage.RenderError(w, "Internal Server Error", http.StatusInternalServerError)
        return
    }

    tmpl, err := template.ParseFiles("static/templates/profile.html")
    if err != nil {
        log.Println("Template parse error:", err)
		errorpage.RenderError(w, "Internal Server Error", http.StatusInternalServerError)
        return
    }
    if err := tmpl.Execute(w, p); err != nil {
        log.Println("Template execution error:", err)
		errorpage.RenderError(w, "Internal Server Error", http.StatusInternalServerError)
        return
    }
}
