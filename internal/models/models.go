package models

import "time"

type Comment struct {
	Username  string
	Text      string
	CreatedAt time.Time
}

type Post struct {
	PostID       int
	Username     string
	PostText     string
	Categories   []string
	CreatedAt    time.Time
	Comments     []Comment
	LikeCount    int
	DislikeCount int
}


type ProfileData struct {
    Username     string
    Email        string
    FirstName    string
    LastName     string
    MyPosts      int
    MyLikesGiven int
    MyComments   int
}


type HomePageData struct {
	Posts   []Post
	IsGuest bool
}
