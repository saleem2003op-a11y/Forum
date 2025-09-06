package landing

import (
	"forum/internal/db"
	"forum/internal/errorpage"
	"html/template"
	"log"
	"net/http"
)

var tmpl = template.Must(template.ParseFiles("static/templates/landing.html"))

func Landing(w http.ResponseWriter, r *http.Request) {
	
	if r.URL.Path != "/" {
		errorpage.RenderError(w, "page Not Found", http.StatusNotFound)
		return
	}

	// GET only
	if r.Method != http.MethodGet {
		errorpage.RenderError(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	// If already logged in, bounce to /home
	if cookie, err := r.Cookie("Session_Token"); err == nil && db.ValidSession(cookie.Value) {
		http.Redirect(w, r, "/home", http.StatusSeeOther)
		return
	}

	// Render landing
	if err := tmpl.Execute(w, nil); err != nil {
		log.Println("landing template execute error:", err)
		errorpage.RenderError(w, "Internal Server Error", http.StatusInternalServerError)
	}
}
