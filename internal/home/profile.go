package home

import (
	"forum/internal/db"
	"forum/internal/models"
	"html/template"
	"log"
	"net/http"
	
)

func Profile(w http.ResponseWriter, r *http.Request) {
	userID, err := db.GetUserID(r)
	if err != nil {
		log.Println(err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	var profile models.ProfileData
	err = db.DB.QueryRow(
		`SELECT User_Name, Email, IFNULL(First_Name, ''), IFNULL(Last_Name, '')
		 FROM users WHERE User_ID = ?`, userID,
	).Scan(&profile.Username, &profile.Email, &profile.FirstName, &profile.LastName)
	if err != nil {
		log.Println("Profile query error:", err)
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}
	tmpl, err := template.ParseFiles("static/templates/profile.html")
	if err != nil {
		log.Println("Template parse error:", err)
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}
	err = tmpl.Execute(w, profile)
	if err != nil {
		log.Println("Template execution error:", err)
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}
}
