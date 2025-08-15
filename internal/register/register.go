// internal/register/register.go
package register

import (
	"forum/internal/db"
	"html/template"
	"net/http"
	"regexp"
)

type RegisterPageData struct {
	Error string
}

var tmpl = template.Must(template.ParseFiles("static/templates/index.html"))

// Register handles both GET (show register form) and POST (process registration)
func Register(w http.ResponseWriter, r *http.Request) {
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
		// Process registration form
		firstName := r.FormValue("firstname")
		lastName := r.FormValue("lastname")
		username := r.FormValue("username")
		email := r.FormValue("email")
		password := r.FormValue("password")
		confirm := r.FormValue("confirm")

		//check the fields
		if firstName == "" || lastName == "" || username == "" || email == "" || password == "" || confirm == "" {
			tmpl.Execute(w, RegisterPageData{Error: "All fields are required"})
			return
		}

		//fisrt, last name checker
		namePattern := regexp.MustCompile(`^[A-Za-z]+$`)
		if !namePattern.MatchString(firstName) || !namePattern.MatchString(lastName) {
			tmpl.Execute(w, RegisterPageData{Error: "First and last name must contain only letters"})
			return
		}

		//usr name must be more that 3char
		if len(username) < 3 {
			tmpl.Execute(w, RegisterPageData{Error: "Username must be at least 3 characters"})
			return
		}
		// check if there is any illegal input in the usrname
		usernamePattern := regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
		if !usernamePattern.MatchString(username) {
			tmpl.Execute(w, RegisterPageData{Error: "Username can only contain A–Z, a–z, 0–9, - and _"})
			return
		}

		// check if there is any illegal input in the email
		emailPattern := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
		if !emailPattern.MatchString(email) {
			tmpl.Execute(w, RegisterPageData{Error: "Invalid email format (e.g. example@domain.com)"})
			return
		}

		// Validate passwords match
		if len(password) < 8 {
			tmpl.Execute(w, RegisterPageData{Error: "Password must be at least 8 characters"})
			return
		}
		// check if there is any illegal input in the password
		passwordPattern := regexp.MustCompile(`^[\w!@#\$%\^&\*\-\_\+=:;'",\.<>\?/\\\[\]\{\}\(\)\|` + "`" + `~]+$`)
		if !passwordPattern.MatchString(password) {
			tmpl.Execute(w, RegisterPageData{Error: "Password can only include letters, numbers, and symbols — no spaces"})
			return
		}
		// check the password confirm field
		if password != confirm {
			tmpl.Execute(w, RegisterPageData{Error: "Passwords do not match"})
			return
		}

		// Add user to database
		err := db.AddUser(username, email, password, firstName, lastName)

		if err != nil {
			tmpl.Execute(w, RegisterPageData{Error: err.Error()})
			return
		}

		// Redirect to home page after successful registration
		http.Redirect(w, r, "/login", http.StatusSeeOther)
	}
}
