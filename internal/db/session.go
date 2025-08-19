package db

import (
	"errors"
	"forum/internal/auth"
	"log"
	"net/http"
	"time"
)

func AddSession(email string) (http.Cookie, error) {

	var userID int
	err := DB.QueryRow("SELECT User_ID FROM users WHERE Email = ?",
		email).Scan(&userID)
	if err != nil {
		log.Println("Could not create session token")
		return http.Cookie{}, err
	}

	DeletePastSessions(email)

	token := auth.GenerateToken()
	created := time.Now()
	expires := time.Now().Add(24 * time.Hour)

	_, err = DB.Exec("INSERT INTO sessions (Valid, User_ID, Session_Token, Created_At, Expires_At) VALUES (true, ?, ?, ?, ?)",
		userID, token, created, expires)
	if err != nil {
		log.Println("INSERT ERROR:", err)
		return http.Cookie{}, errors.New("database insert error")
	}

	cookie := http.Cookie{
		Name:     "Session_Token",
		Value:    token,
		Expires:  expires,
		HttpOnly: true,
	}

	return cookie, nil
}

func DeleteSession(value string) {
	_, err := DB.Exec("UPDATE sessions SET Valid = false WHERE Session_Token = ?",
		value)
	if err != nil {
		log.Println("session delete error:", err)
	}
}

func DeletePastSessions(email string) {
	var userID int
	err := DB.QueryRow("SELECT User_ID FROM users WHERE Email = ?",
		email).Scan(&userID)
	if err != nil {
		log.Println("Could not delete past session from database")
	}
	_, err = DB.Exec("UPDATE sessions SET Valid = false WHERE User_ID = ?",
		userID)
	if err != nil {
		log.Println("past sessions delete error:", err)
	}
}

func ValidSession(value string) bool {

	var expirey time.Time
	var valid bool
	err := DB.QueryRow("SELECT Expires_At, Valid FROM sessions WHERE Session_Token = ?",
		value).Scan(&expirey, &valid)
	if err != nil {
		log.Println("error fetching session token from database")
		log.Println(err)
		return false
	}

	return time.Now().Before(expirey) && valid
}
