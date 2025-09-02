package server

import (
	"log"
	"net/http"

	"forum/internal/comment"
	"forum/internal/filter"
	"forum/internal/handlers"
	"forum/internal/home"
	"forum/internal/landing"
	"forum/internal/login"
	"forum/internal/post"
	"forum/internal/register"
	"forum/internal/security"
	"forum/internal/verify"
)

func Server() {
	mux := http.NewServeMux()

	// routes...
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
	mux.HandleFunc("/comment/like", comment.Like)
    mux.HandleFunc("/comment/dislike", comment.DisLike)


	// static
	mux.Handle("/static/", handlers.AccessHandle(http.StripPrefix("/static/", http.FileServer(http.Dir("static")))))



	log.Println("Server running at https://localhost:1001")
log.Fatal(http.ListenAndServeTLS(":1001",
    "localhost.pem", "localhost-key.pem", mux))

}
