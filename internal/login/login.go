package login

import (
	"forum/internal/db"
	"html/template"
	"log"
	"net/http"
)

type LoginPageData struct {
	Error string
}

var tmpl = template.Must(template.ParseFiles("static/templates/login.html"))

func Login(w http.ResponseWriter, r *http.Request) {
	_, err := db.GetUserID(r)
	if err == nil {
		http.Redirect(w, r, "/home", http.StatusSeeOther)
		return
	}

	if r.Method == http.MethodGet {
		tmpl.Execute(w, nil)
		return
	}

	if r.Method == http.MethodPost {
		email := r.FormValue("email")
		password := r.FormValue("password")

		err := db.CheckUser(email, password)
		if err != nil {
			tmpl.Execute(w, LoginPageData{Error: "Invalid email or password"})
			return
		}

		db.DeletePastSessions(email)
		sessionToken, err := db.AddSession(email)
		if err != nil {
			log.Println("Session creation failed:", err)
			tmpl.Execute(w, LoginPageData{Error: "Internal server error"})
			return
		}

		http.SetCookie(w, &sessionToken)
		http.Redirect(w, r, "/home", http.StatusMovedPermanently)
	}
}
