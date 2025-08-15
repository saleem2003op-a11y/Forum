package login

import (
	"forum/internal/db"
	"log"
	"net/http"
	"time"
)

func Welcome(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("Session_Token")

	if cookie == nil || err != nil {
		log.Println("No session cookie found, redirecting to login page")
		http.Redirect(w, r, "/login", http.StatusMovedPermanently)
		return
	}

	var Expires_At time.Time
	err = db.DB.QueryRow("SELECT Expires_At FROM sessions WHERE Session_Token = ?", cookie.Value).Scan(&Expires_At)
	if err != nil {
		log.Println("Session query error:", err)
		http.Error(w, "Session not found or invalid", http.StatusUnauthorized)
		return
	}

	if !db.ValidSession(cookie.Value) {
		log.Println("Invalid session found, deleting token and redirecting to /login")
		db.DeleteSession(cookie.Value)
		http.Redirect(w, r, "/login", http.StatusMovedPermanently)
	}
	http.Redirect(w, r, "/home", http.StatusMovedPermanently)

}
