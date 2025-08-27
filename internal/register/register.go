// Fixed register.go
package register

import (
	"forum/internal/auth"
	"forum/internal/db"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"regexp"
)

type RegisterPageData struct {
	Error string
}

var tmpl = template.Must(template.ParseFiles("static/templates/index.html"))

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
		// Get form values
		firstName := r.FormValue("firstname")
		lastName := r.FormValue("lastname")
		username := r.FormValue("username")
		email := r.FormValue("email")
		password := r.FormValue("password")
		confirm := r.FormValue("confirm")

		// Validation (your existing code is fine)
		if firstName == "" || lastName == "" || username == "" || email == "" || password == "" || confirm == "" {
			tmpl.Execute(w, RegisterPageData{Error: "All fields are required"})
			return
		}

		namePattern := regexp.MustCompile(`^[A-Za-z]+$`)
		if !namePattern.MatchString(firstName) || !namePattern.MatchString(lastName) {
			tmpl.Execute(w, RegisterPageData{Error: "First and last name must contain only letters"})
			return
		}

		if len(username) < 3 {
			tmpl.Execute(w, RegisterPageData{Error: "Username must be at least 3 characters"})
			return
		}

		usernamePattern := regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
		if !usernamePattern.MatchString(username) {
			tmpl.Execute(w, RegisterPageData{Error: "Username can only contain A–Z, a–z, 0–9, - and _"})
			return
		}

		emailPattern := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
		if !emailPattern.MatchString(email) {
			tmpl.Execute(w, RegisterPageData{Error: "Invalid email format (e.g. example@domain.com)"})
			return
		}

		if len(password) < 8 {
			tmpl.Execute(w, RegisterPageData{Error: "Password must be at least 8 characters"})
			return
		}
		hasLetter := regexp.MustCompile(`[A-Za-z]`).MatchString(password)
		hasDigit := regexp.MustCompile(`\d`).MatchString(password)
		hasSymbol := regexp.MustCompile(`[^A-Za-z\d\s]`).MatchString(password)
		hasSpace := regexp.MustCompile(`\s`).MatchString(password)
		
		if !hasLetter {
			tmpl.Execute(w, RegisterPageData{Error: "Password must contain at least one letter"})
			return
		}
		if !hasDigit {
			tmpl.Execute(w, RegisterPageData{Error: "Password must contain at least one number"})
			return
		}
		if !hasSymbol {
			tmpl.Execute(w, RegisterPageData{Error: "Password must contain at least one symbol"})
			return
		}
		if hasSpace {
			tmpl.Execute(w, RegisterPageData{Error: "Password cannot contain spaces"})
			return
		}

		if password != confirm {
			tmpl.Execute(w, RegisterPageData{Error: "Passwords do not match"})
			return
		}

		
		err := db.AddUser(username, email, password, firstName, lastName)
		if err != nil {
			tmpl.Execute(w, RegisterPageData{Error: err.Error()})
			return
		}

		otp := auth.Generate6()
		log.Printf("Generated OTP for %s: %s", email, otp) // Debug log

		if _, err := db.DB.Exec(`UPDATE users SET Email_OTP = ? WHERE Email = ?`, otp, email); err != nil {
    log.Printf("Failed to save OTP k kkkkkkk: %v", err)
    tmpl.Execute(w, RegisterPageData{Error: "Could not save OTP"})
    return
}

log.Printf("Attempting to send OTP to %s", email)
if err := auth.SendOTP(email, otp); err != nil {
    log.Printf("SMTP SendOTP failed for %s: %v", email, err)
    tmpl.Execute(w, RegisterPageData{Error: "Could not send verification email. Please try again."})
    return
}

log.Printf("✅ OTP sent successfully to %s", email)

// 5. Redirect to verify page
http.Redirect(w, r, "/verify?email="+url.QueryEscape(email), http.StatusSeeOther)
		return
	}
}