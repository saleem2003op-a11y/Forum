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

	if r.Method == http.MethodGet {
		cookie, err := r.Cookie("Session_Token")
		if err == nil {
			if db.ValidSession(cookie.Value) {
				http.Redirect(w, r, "/home", http.StatusSeeOther) 
				return
			}
		}

		
		err = tmpl.Execute(w, LoginPageData{})
		if err != nil {
			log.Println("template execute error:", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
		}
		return
	}

	
	if r.Method == http.MethodPost {
		cookie, err := r.Cookie("Session_Token")
		if err == nil {
			if db.ValidSession(cookie.Value) {
				err = tmpl.Execute(w, LoginPageData{
					Error: "You're already logged in. Please log out first to switch accounts.",
				})
				if err != nil {
					log.Println("template execute error:", err)
					http.Error(w, "Internal server error", http.StatusInternalServerError)
				}
				return
			}
		}

		
		err = r.ParseForm()
		if err != nil {
			log.Println("parse form error:", err)
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}

		email := r.FormValue("email")
		password := r.FormValue("password")

		
		err = db.CheckUser(email, password)
		if err != nil {
			err2 := tmpl.Execute(w, LoginPageData{Error: "Invalid email or password"})
			if err2 != nil {
				log.Println("template execute error:", err2)
				http.Error(w, "Internal server error", http.StatusInternalServerError)
			}
			return
		}

		
		db.DeletePastSessions(email)
		sessionCookie, err := db.AddSession(email)
		if err != nil {
			log.Println("session creation failed:", err)
			err2 := tmpl.Execute(w, LoginPageData{Error: "Internal server error"})
			if err2 != nil {
				log.Println("template execute error:", err2)
				http.Error(w, "Internal server error", http.StatusInternalServerError)
			}
			return
		}

		http.SetCookie(w, &sessionCookie)
		http.Redirect(w, r, "/home", http.StatusSeeOther)
		return
	}

	
	http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
}
