package verify

import (
	"forum/internal/db"
	"forum/internal/errorpage"
	"forum/internal/pending"
	"html/template"
	"net/http"
)

type pageData struct {
	Email string
	Error string
	Info  string
}

var (
	otpAttempts    = make(map[string]int)
	maxOTPAttempts = 2
)

func Show(w http.ResponseWriter, r *http.Request) {
	email := r.URL.Query().Get("email")
	t := template.Must(template.ParseFiles("static/templates/verify.html"))
	_ = t.Execute(w, pageData{Email: email})
}

func Submit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		errorpage.RenderError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	email := r.FormValue("email")
	code := r.FormValue("code")

	pu, ok := pending.Get(email)
	if !ok {
		render(w, email, "No pending registration. Please register again.", "")
		return
	}

	if pu.OTP != code {
		otpAttempts[email]++
		if otpAttempts[email] >= maxOTPAttempts {
			pending.Delete(email)
			render(w, email, "Too many invalid attempts. Please register again.", "")
			return
		}
		render(w, email, "Invalid code. Try again.", "")
		return
	}

	if err := db.AddUser(pu.Username, pu.Email, pu.Password, pu.FirstName, pu.LastName); err != nil {
		render(w, email, "Could not create user", "")
		return
	}

	pending.Delete(email)
	delete(otpAttempts, email)

	http.Redirect(w, r, "/login", http.StatusSeeOther)

}

func Cancel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		errorpage.RenderError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	http.Redirect(w, r, "/register", http.StatusSeeOther)
	return
}

func render(w http.ResponseWriter, email, errMsg, info string) {
	t := template.Must(template.ParseFiles("static/templates/verify.html"))
	_ = t.Execute(w, pageData{Email: email, Error: errMsg, Info: info})
}
