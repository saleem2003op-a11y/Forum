package login

import (
	"forum/internal/db"
	"log"
	"net/http"
)

func Logout(w http.ResponseWriter, r *http.Request) {
	userID, err := db.GetUserID(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	db.Logout(userID)
	log.Printf("Successfully logged out: %v\n", userID)
	http.Redirect(w, r, "/login", 303)
}
