package models

type Comment struct {
	Username string
	Text     string
}

type Post struct {
	PostID   int
	Username string
	PostText string
	Comments []Comment
}
type ProfileData struct {
	Username  string
	Email     string
	FirstName string
	LastName  string
}