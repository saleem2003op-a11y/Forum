package db

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func InitDB() {
	var err error
	DB, err = sql.Open("sqlite3", "./forum.db")
	if err != nil {
		log.Fatal("Failed to open database:", err)
	}

	if err = DB.Ping(); err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	createTables()
}

func createTables() {
	schema := `
CREATE TABLE IF NOT EXISTS user_roles (
	User_Role_ID INTEGER PRIMARY KEY AUTOINCREMENT,
	User_Role_Text TEXT
);

CREATE TABLE IF NOT EXISTS users (
	User_ID INTEGER PRIMARY KEY AUTOINCREMENT,
	User_Name TEXT NOT NULL,
	Password BLOB NOT NULL,
	Email TEXT NOT NULL UNIQUE,
	First_Name TEXT,
	Last_Name TEXT,
	Email_Verified INTEGER DEFAULT 0, -- 0 = not verified, 1 = verified
	Email_OTP TEXT, -- latest 6-digit OTP code
	DOB TEXT,  -- FIXED: Added TEXT data type
	User_Role_ID INTEGER,
	FOREIGN KEY (User_Role_ID) REFERENCES user_roles(User_Role_ID)
);

CREATE TABLE IF NOT EXISTS images (
	Image_ID INTEGER PRIMARY KEY AUTOINCREMENT,
	Image_Reference TEXT,
	Image_data BLOB,
	Image_Filename TEXT,
	Image_mimetype TEXT,
	Image_Width TEXT,
	Image_Height TEXT,
	Image_Size TEXT,
	Usage_Type_ID INTEGER
);

CREATE TABLE IF NOT EXISTS usage_types (
	Usage_Type_ID INTEGER PRIMARY KEY AUTOINCREMENT,
	Usage_Type_Text TEXT
);

CREATE TABLE IF NOT EXISTS posts (
	Post_ID INTEGER PRIMARY KEY AUTOINCREMENT,
	Post_Text TEXT,
	User_ID INTEGER,
	Image_ID INTEGER,
	Category TEXT,
	Created_At DATETIME DEFAULT CURRENT_TIMESTAMP,
	FOREIGN KEY (User_ID) REFERENCES users(User_ID),
	FOREIGN KEY (Image_ID) REFERENCES images(Image_ID)
);

CREATE TABLE IF NOT EXISTS categories (
    Category_ID INTEGER PRIMARY KEY AUTOINCREMENT,
    Category_Name TEXT UNIQUE NOT NULL
);

CREATE TABLE IF NOT EXISTS post_categories (
    Post_ID INTEGER,
    Category_ID INTEGER,
    PRIMARY KEY (Post_ID, Category_ID),
    FOREIGN KEY (Post_ID) REFERENCES posts(Post_ID),
    FOREIGN KEY (Category_ID) REFERENCES categories(Category_ID)
);

CREATE TABLE IF NOT EXISTS comments (
	Comment_ID INTEGER PRIMARY KEY AUTOINCREMENT,
	Comment_Text TEXT,
	Post_ID INTEGER,
	User_ID INTEGER,
	Created_At DATETIME DEFAULT CURRENT_TIMESTAMP,
	FOREIGN KEY (Post_ID) REFERENCES posts(Post_ID),
	FOREIGN KEY (User_ID) REFERENCES users(User_ID)
);

CREATE TABLE IF NOT EXISTS comment_likes (
	Comment_Like_ID INTEGER PRIMARY KEY AUTOINCREMENT,
	Comment_Like BOOLEAN,
	Post_ID INTEGER,
	User_ID INTEGER,
	Comment_ID INTEGER,
	FOREIGN KEY (Post_ID) REFERENCES posts(Post_ID),
	FOREIGN KEY (User_ID) REFERENCES users(User_ID),
	FOREIGN KEY (Comment_ID) REFERENCES comments(Comment_ID)
);

CREATE TABLE IF NOT EXISTS post_likes (
	Post_Like_ID INTEGER PRIMARY KEY AUTOINCREMENT,
	Post_Like BOOLEAN,
	User_ID INTEGER,
	Post_ID INTEGER,
	FOREIGN KEY (User_ID) REFERENCES users(User_ID),
	FOREIGN KEY (Post_ID) REFERENCES posts(Post_ID)
);

CREATE TABLE IF NOT EXISTS notification_types (
	Notification_Type_ID INTEGER PRIMARY KEY AUTOINCREMENT,
	Notification_Type_Text TEXT
);

CREATE TABLE IF NOT EXISTS notifications (
	Notification_ID INTEGER PRIMARY KEY AUTOINCREMENT,
	Notification_Reference TEXT,
	Notification_Text TEXT,
	User_ID INTEGER,
	Notification_Type_ID INTEGER,
	FOREIGN KEY (User_ID) REFERENCES users(User_ID),
	FOREIGN KEY (Notification_Type_ID) REFERENCES notification_types(Notification_Type_ID)
);

CREATE TABLE IF NOT EXISTS sessions (
	Session_ID INTEGER PRIMARY KEY AUTOINCREMENT,
	Valid BOOLEAN,
	User_ID INTEGER NOT NULL,
	Session_Token TEXT NOT NULL UNIQUE,
	Created_At DATETIME DEFAULT CURRENT_TIMESTAMP,
	Expires_At DATETIME,
	FOREIGN KEY (User_ID) REFERENCES users(User_ID)
);
CREATE TABLE IF NOT EXISTS comment_likes (
  Comment_Like_ID INTEGER PRIMARY KEY AUTOINCREMENT,
  Comment_Like BOOLEAN NOT NULL,              
  User_ID INTEGER NOT NULL,
  Comment_ID INTEGER NOT NULL,
  Created_At DATETIME DEFAULT CURRENT_TIMESTAMP,
  UNIQUE(User_ID, Comment_ID),
  FOREIGN KEY (User_ID) REFERENCES users(User_ID) ON DELETE CASCADE,
  FOREIGN KEY (Comment_ID) REFERENCES comments(Comment_ID) ON DELETE CASCADE
);
`
	_, err := DB.Exec(schema)
	if err != nil {
		log.Fatal("Failed to create tables:", err)
	}
}
