package server

import (
		"forum/internal/verify"
	"forum/internal/comment"
	"forum/internal/filter"
	"forum/internal/home"
	"forum/internal/landing"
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
	mux.HandleFunc("/", landing.Landing)

	mux.Handle("/login", security.RateLimit(http.HandlerFunc(login.Login)))
	mux.HandleFunc("/logout", login.Logout)

	mux.HandleFunc("/register", register.Register)
	mux.HandleFunc("/home", home.MainPage)
	mux.HandleFunc("/post", post.CreatePost)
	mux.HandleFunc("/comment", comment.CreateComment)
	mux.HandleFunc("/myposts", post.MyPost)
	mux.HandleFunc("/like", post.Like)
	mux.HandleFunc("/dislike", post.DisLike)
	mux.HandleFunc("/profile", home.Profile)
	mux.HandleFunc("/filtered-posts", filter.FilteredPosts)
	mux.HandleFunc("/verify", verify.Show)
	mux.HandleFunc("/verify/submit", verify.Submit)
	mux.HandleFunc("/verify/cancel", verify.Cancel)
	mux.HandleFunc("/mylikes", post.MyLikes)
	// Static files
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))

	log.Println("Server running at http://localhost:8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal("Server failed:", err)
	}
}
