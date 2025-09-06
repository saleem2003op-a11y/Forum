package login

import (
	"forum/internal/db"
	"forum/internal/errorpage"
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
			errorpage.RenderError(w, "Internal Server Error", http.StatusInternalServerError)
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
				errorpage.RenderError(w, "Internal Server Error", http.StatusInternalServerError)
			}
			return
		}

		if err := r.ParseForm(); err != nil {
			log.Println("parse form error:", err)
			errorpage.RenderError(w, "Bad Request", http.StatusBadRequest)
			return
		}

		email := strings.TrimSpace(r.FormValue("email"))
		password := r.FormValue("password")

		if email == "" || password == "" {
			tmpl.Execute(w, LoginPageData{
				Error: "Email and password are required",
				Email: email,
			})
			return
		}

		if !validEmailFormat(email) {
			tmpl.Execute(w, LoginPageData{
				Error: "Invalid email format (e.g. example@domain.com)",
				Email: email,
			})
			return
		}

		if len(password) < 8 {
			tmpl.Execute(w, LoginPageData{
				Error: "Password must be at least 8 characters",
				Email: email,
			})
			return
		}
   loweremail:= strings.ToLower(email)
		if err := db.CheckUser(loweremail, password); err != nil {
			tmpl.Execute(w, LoginPageData{
				Error: "Invalid email or password",
				Email: email,
			})
			return
		}
       
		db.DeletePastSessions(loweremail)
		sessionCookie, err := db.AddSession(loweremail)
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

	// Unsupported method
	errorpage.RenderError(w, "Method Not Allowed", http.StatusMethodNotAllowed)
}

// helper
func validEmailFormat(email string) bool {
	pattern := `^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`
	return regexp.MustCompile(pattern).MatchString(email)
}
