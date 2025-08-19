package models

type Comment struct {
	Username string
	Text     string
}

type Post struct {
	PostID       int
	Username     string
	PostText     string
	Comments     []Comment
	LikeCount    int
	DislikeCount int
}
type ProfileData struct {
	Username  string
	Email     string
	FirstName string
	LastName  string
}

type HomePageData struct {
	Posts   []Post
	IsGuest bool
}