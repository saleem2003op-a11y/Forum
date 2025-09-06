package register

import (
	"forum/internal/auth"
	"forum/internal/db"
	"forum/internal/pending"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strings"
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
	
      lowuser:= strings.ToLower(username)
	  lowemail := strings.ToLower(email)
	var usernameExists int
	err := db.DB.QueryRow("SELECT COUNT(*) FROM users WHERE User_Name = ?", lowuser).Scan(&usernameExists)
	if err != nil {
		log.Println("username check error:", err)
		return
	}
	if usernameExists > 0 {
	tmpl.Execute(w, RegisterPageData{Error: "username is already registered"})
          return
	}

	var emailExists int
	err = db.DB.QueryRow("SELECT COUNT(*) FROM users WHERE Email = ?", lowemail).Scan(&emailExists)
	if err != nil {
		log.Println("email check error:", err)
		return
	}
	if emailExists > 0 {
		tmpl.Execute(w, RegisterPageData{Error: "email is already registered"})
		return
	}

		namePattern := regexp.MustCompile(`^[A-Za-z]{2,40}$`)
		if !namePattern.MatchString(firstName) || !namePattern.MatchString(lastName) {
			tmpl.Execute(w, RegisterPageData{Error: "First and last name must be 2–40 letters (A–Z only)"})
			return
		}

		if len(username) < 3 || len(username) > 20 {
			tmpl.Execute(w, RegisterPageData{Error: "Username must be 3–20 characters"})
			return
		}
		usernamePattern := regexp.MustCompile(`^[A-Za-z0-9](?:[A-Za-z0-9_-]{1,18}[A-Za-z0-9])?$`)
		if !usernamePattern.MatchString(username) {
			tmpl.Execute(w, RegisterPageData{Error: "Username can use A–Z, a–z, 0–9, _ or -, no spaces, and cannot start/end with _ or -"})
			return
		}

		emailPattern := regexp.MustCompile(`^[a-zA-Z0-9](?:[a-zA-Z0-9._%+\-]{0,63}[a-zA-Z0-9])?@[A-Za-z0-9](?:[A-Za-z0-9\-]{0,61}[A-Za-z0-9])?(?:\.[A-Za-z]{2,})+$`)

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

		otp := auth.Generate6()
		log.Printf("Generated OTP for %s: %s", email, otp)

		if err := auth.SendOTP(lowemail, otp); err != nil {
			tmpl.Execute(w, RegisterPageData{Error: "Could not send verification email"})
			return
		}

		// Save in memory instead of DB
		pending.Put(&pending.User{
			FirstName: firstName,
			LastName:  lastName,
			Username:  lowuser,
			Email:     lowemail,
			Password:  password,
			OTP:       otp,
		})

		log.Printf("✅ OTP sent successfully to %s", email)

		// 5. Redirect to verify page
		http.Redirect(w, r, "/verify?email="+url.QueryEscape(lowemail), http.StatusSeeOther)
		return
	}
}