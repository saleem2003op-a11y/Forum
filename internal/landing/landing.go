package landing

import (
	"forum/internal/db"
	"html/template"
	"net/http"
)

var tmpl = template.Must(template.ParseFiles("static/templates/landing.html"))

func Landing(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("Session_Token")
	if err == nil && db.ValidSession(cookie.Value) {
		http.Redirect(w, r, "/home", http.StatusSeeOther)
		return
	}

	tmpl.Execute(w, nil)
}
