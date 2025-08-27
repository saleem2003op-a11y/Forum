package server

import (
	"forum/internal/comment"
	"forum/internal/home"
	"forum/internal/login"
	"forum/internal/post"
	"forum/internal/register"
	"forum/internal/security"
	_ "forum/internal/utils"
	"log"
	"net/http"
)

func Server() {
	mux := http.NewServeMux()

	// Routes
	mux.HandleFunc("/", login.Welcome)    
	mux.Handle("/login", security.RateLimit(http.HandlerFunc(login.Login)))
	mux.HandleFunc("/logout", login.Logout)
	mux.HandleFunc("/register", register.Register) // Handle register page and POST
	mux.HandleFunc("/home", home.MainPage)         // Home page
	mux.HandleFunc("/post", post.CreatePost)       // New post page
	mux.HandleFunc("/comment", comment.CreateComment)
	mux.HandleFunc("/myposts", post.MyPost)
	mux.HandleFunc("/like", post.Like)
	mux.HandleFunc("/dislike", post.DisLike)
	mux.HandleFunc("/profile", home.Profile)
	mux.HandleFunc("/mylikes", post.MyLikes)

	// Static files
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))

	log.Println("Server running at http://localhost:8080")
	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatal("Server failed:", err)
	}
}
