package db

import (
	"errors"
	"log"
	"net/http"

	"golang.org/x/crypto/bcrypt"
)

func AddUser(username, email, password, firstName, lastName string) error {

	if username == "" || email == "" || password == "" {
		return errors.New("username, email, and password are required")
	}

	
	var usernameExists int
	err := DB.QueryRow("SELECT COUNT(*) FROM users WHERE User_Name = ?", username).Scan(&usernameExists)
	if err != nil {
		log.Println("username check error:", err)
		return errors.New("database error")
	}
	if usernameExists > 0 {
		return errors.New("username is already taken")
	}

	var emailExists int
	err = DB.QueryRow("SELECT COUNT(*) FROM users WHERE Email = ?", email).Scan(&emailExists)
	if err != nil {
		log.Println("email check error:", err)
		return errors.New("database error")
	}
	if emailExists > 0 {
		return errors.New("email is already registered")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Println("password hash error:", err)
		return errors.New("failed to secure password")
	}

	_, err = DB.Exec(`
		INSERT INTO users (User_Name, Password, Email, First_Name, Last_Name)
		VALUES (?, ?, ?, ?, ?)
	`, username, hashedPassword, email, firstName, lastName)
	if err != nil {
		log.Println("insert user error:", err)
		return errors.New("failed to create user")
	}

	return nil
}

func CheckUser(email, password string) error {
	if email == "" || password == "" {
		return errors.New("email and passworda are required")
	}

	var userID int
	var hashedPassword []byte
	var username string

	err := DB.QueryRow("SELECT User_ID, User_Name, Password FROM users WHERE Email = ?", email).Scan(&userID, &username, &hashedPassword)
	if err != nil {
		log.Println("User not found:", err)
		return errors.New("invalid email or password")
	}

	err = bcrypt.CompareHashAndPassword(hashedPassword, []byte(password))
	if err != nil {
		log.Println("Invalid password:", err)
		return errors.New("invalid email or password")
	}

	log.Println("User logged in:", username)
	return nil
}

func GetUserID(r *http.Request) (int, error) {
	cookie, err := r.Cookie("Session_Token")
	if err != nil {
		log.Println("No session cookie found:", err)
		return -1, err
	}

	var userID int
	err = DB.QueryRow("SELECT User_ID FROM sessions WHERE Session_Token = ?", cookie.Value).Scan(&userID)
	if err != nil {
		log.Println("Session query error:", err)
		return -1, err
	}

	if ValidSession(cookie.Value) {
		return userID, nil
	} else {
		return -1, errors.New("invalid session")
	}
}

func Logout(userID int) error {
	_, err := DB.Exec("UPDATE sessions SET Valid = false WHERE User_ID = ?",
		userID)
	if err != nil {
		log.Println("session delete error:", err)
	}
	return err
}
