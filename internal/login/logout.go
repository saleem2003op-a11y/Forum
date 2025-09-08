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

	// Call db logout
	if err := db.Logout(userID, w); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	log.Printf("Successfully logged out: %v\n", userID)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
