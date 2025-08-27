package verify

import (
	"database/sql"
	"forum/internal/db"
	"html/template"
	"net/http"
)

type pageData struct {
	Email string
	Error string
	Info  string
}
var (
    otpAttempts   = make(map[string]int)
    maxOTPAttempts = 2
)

func Show(w http.ResponseWriter, r *http.Request) {
	email := r.URL.Query().Get("email")
	t := template.Must(template.ParseFiles("static/templates/verify.html"))
	_ = t.Execute(w, pageData{Email: email})
}

func Submit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	email := r.FormValue("email")
	code := r.FormValue("code")

	var stored string
	err := db.DB.QueryRow(`SELECT Email_OTP FROM users WHERE Email = ?`, email).Scan(&stored)
	if err != nil {
		if err == sql.ErrNoRows {
			render(w, email, "Account not found", "")
			return
		}
		render(w, email, "Server error", "")
		return
	}
if stored == "" || stored != code {
    otpAttempts[email]++
    if otpAttempts[email] >= maxOTPAttempts {
        // delete only if still unverified
        _, _ = db.DB.Exec(`DELETE FROM users WHERE Email = ? AND Email_Verified = 0`, email)
        delete(otpAttempts, email)
        render(w, email, "Too many invalid attempts. Registration removed — please register again.", "")
        return
    }
    render(w, email, "Invalid code. Try again.", "")
    return
}

	// success: mark verified and clear the OTP
_, _ = db.DB.Exec(`UPDATE users SET Email_Verified = 1, Email_OTP = NULL WHERE Email = ?`, email)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func Cancel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	email := r.FormValue("email")
	if email == "" {
		http.Redirect(w, r, "/register", http.StatusSeeOther)
		return
	}

	// Delete only if still unverified (safety)
	_, _ = db.DB.Exec(`DELETE FROM users WHERE Email = ? AND Email_Verified = 0`, email)

	// If you keep in-memory OTP attempt counters, clear them here:
	// delete(otpAttempts, email)

	http.Redirect(w, r, "/register", http.StatusSeeOther)
}

func render(w http.ResponseWriter, email, errMsg, info string) {
	t := template.Must(template.ParseFiles("static/templates/verify.html"))
	_ = t.Execute(w, pageData{Email: email, Error: errMsg, Info: info})
}
