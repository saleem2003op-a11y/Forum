package login

import (
	"forum/internal/db"
	"html/template"
	"log"
	"net/http"
	"regexp"
	"strings"
)

type LoginPageData struct {
	Error string
	Email string
}

var tmpl = template.Must(template.ParseFiles("static/templates/login.html"))

func Login(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		cookie, err := r.Cookie("Session_Token")
		if err == nil && db.ValidSession(cookie.Value) {
			http.Redirect(w, r, "/home", http.StatusSeeOther)
			return
		}

		if err := tmpl.Execute(w, LoginPageData{}); err != nil {
			log.Println("template execute error:", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
		}
		return
	}

	if r.Method == http.MethodPost {
		cookie, err := r.Cookie("Session_Token")
		if err == nil && db.ValidSession(cookie.Value) {
			err := tmpl.Execute(w, LoginPageData{
				Error: "You're already logged in. Please log out first to switch accounts.",
			})
			if err != nil {
				log.Println("template execute error:", err)
				http.Error(w, "Internal server error", http.StatusInternalServerError)
			}
			return
		}

		if err := r.ParseForm(); err != nil {
			log.Println("parse form error:", err)
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}

		email := strings.TrimSpace(r.FormValue("email"))
		password := r.FormValue("password")

		// 1. Empty fields
		if email == "" || password == "" {
			tmpl.Execute(w, LoginPageData{
				Error: "Email and password are required",
				Email: email,
			})
			return
		}

		// 2. Invalid format
		if !validEmailFormat(email) {
			tmpl.Execute(w, LoginPageData{
				Error: "Invalid email format (e.g. example@domain.com)",
				Email: email,
			})
			return
		}

		// 3. Password length check (optional but recommended)
		if len(password) < 8 {
			tmpl.Execute(w, LoginPageData{
				Error: "Password must be at least 8 characters",
				Email: email,
			})
			return
		}

		// 4. Check credentials
		if err := db.CheckUser(email, password); err != nil {
			tmpl.Execute(w, LoginPageData{
				Error: "Invalid email or password",
				Email: email,
			})
			return
		}

		// 5. Create session
		db.DeletePastSessions(email)
		sessionCookie, err := db.AddSession(email)
		if err != nil {
			log.Println("session creation failed:", err)
			tmpl.Execute(w, LoginPageData{
				Error: "Internal server error",
				Email: email,
			})
			return
		}

		http.SetCookie(w, &sessionCookie)
		http.Redirect(w, r, "/home", http.StatusSeeOther)
		return
	}

	http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
}

// helper
func validEmailFormat(email string) bool {
	pattern := `^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`
	return regexp.MustCompile(pattern).MatchString(email)
}
