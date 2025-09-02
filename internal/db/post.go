package db

import (
	"errors"
	"fmt"
	"log"
)
// func ensurePostExists(postID int) error {
// 	var one int
// 	err := DB.QueryRow(`SELECT 1 FROM posts WHERE Post_ID = ?`, postID).Scan(&one)
// if err != nil {
// 		log.Println("username check error:", err)
// 		return errors.New("database error")
// 	}
// 	return err
// }
func AddLike(userID, postID int) error {
	var like bool
	var likeID int
	
	err := DB.QueryRow("SELECT Post_Like, Post_Like_ID FROM post_likes WHERE User_ID = ? AND Post_ID = ?",
		userID, postID).Scan(&like, &likeID)
	

	if likeID == 0 {
		_, err := DB.Exec("INSERT INTO post_likes (Post_Like, User_ID, Post_ID) VALUES (?, ?, ?)",
			1, userID, postID)
		if err != nil {
			log.Println("INSERT ERROR:", err)
			return errors.New("database insert error")
		}
	} else if like == false {
		err := DB.QueryRow("SELECT Post_Like_ID FROM post_likes WHERE User_ID = ? AND Post_ID = ?",
			userID, postID).Scan(&likeID)

		_, err = DB.Exec("UPDATE post_likes SET Post_Like = 1 WHERE Post_Like_ID = ?",
			likeID)
		if err != nil {
			log.Println("INSERT ERROR:", err)
			return errors.New("database insert error")
		}
	} else if like == true {
		err := DB.QueryRow("SELECT Post_Like_ID FROM post_likes WHERE User_ID = ? AND Post_ID = ?",
			userID, postID).Scan(&likeID)

		_, err = DB.Exec("DELETE FROM post_likes WHERE Post_Like_ID = ?",
			likeID)
		if err != nil {
			log.Println("DELETE ERROR:", err)
			return errors.New("database delete error")
		}
	}

	return err
}

func AddDisLike(userID, postID int) error {
	var like bool
	var likeID int
	err := DB.QueryRow("SELECT Post_Like, Post_Like_ID FROM post_likes WHERE User_ID = ? AND Post_ID = ?",
		userID, postID).Scan(&like, &likeID)

	if likeID == 0 {
		_, err := DB.Exec("INSERT INTO post_likes (Post_Like, User_ID, Post_ID) VALUES (?, ?, ?)",
			0, userID, postID)
		if err != nil {
			log.Println("INSERT ERROR:", err)
			return errors.New("database insert error")
		}
	} else if like == true {
		err := DB.QueryRow("SELECT Post_Like_ID FROM post_likes WHERE User_ID = ? AND Post_ID = ?",
			userID, postID).Scan(&likeID)
		fmt.Println(likeID)

		_, err = DB.Exec("UPDATE post_likes SET Post_Like = 0 WHERE Post_Like_ID = ?",
			likeID)
		if err != nil {
			log.Println("INSERT ERROR:", err)
			return errors.New("database insert error")
		}
	} else if like == false {
		err := DB.QueryRow("SELECT Post_Like_ID FROM post_likes WHERE User_ID = ? AND Post_ID = ?",
			userID, postID).Scan(&likeID)

		_, err = DB.Exec("DELETE FROM post_likes WHERE Post_Like_ID = ?",
			likeID)
		if err != nil {
			log.Println("DELETE ERROR:", err)
			return errors.New("database delete error")
		}
	}

	return err
}

func CountLikes(postID int) (int, error) {
    var count int
    err := DB.QueryRow("SELECT COUNT(*) FROM post_likes WHERE Post_ID = ? AND Post_Like = 1", postID).Scan(&count)
    return count, err
}

func CountDislikes(postID int) (int, error) {
    var count int
    err := DB.QueryRow("SELECT COUNT(*) FROM post_likes WHERE Post_ID = ? AND Post_Like = 0", postID).Scan(&count)
    return count, err
}

// Comemnet Likes

func AddCommentLike(userID, commentID int, like bool) error {
	var existingID int
	var existingLike bool

	err := DB.QueryRow(`
		SELECT Comment_Like_ID, Comment_Like
		FROM comment_likes
		WHERE User_ID = ? AND Comment_ID = ?
	`, userID, commentID).Scan(&existingID, &existingLike)

	if err == nil {
		if existingLike == like {
			_, err := DB.Exec(`DELETE FROM comment_likes WHERE Comment_Like_ID = ?`, existingID)
			return err
		}
		_, err := DB.Exec(`UPDATE comment_likes SET Comment_Like = ? WHERE Comment_Like_ID = ?`, like, existingID)
		return err
	}

	_, err = DB.Exec(`
		INSERT INTO comment_likes (Comment_Like, User_ID, Comment_ID)
		VALUES (?, ?, ?)
	`, like, userID, commentID)
	return err
}

func CountCommentLikes(commentID int) (int, error) {
	var n int
	err := DB.QueryRow(`
		SELECT COUNT(*) FROM comment_likes
		WHERE Comment_ID = ? AND Comment_Like = 1
	`, commentID).Scan(&n)
	return n, err
}

func CountCommentDislikes(commentID int) (int, error) {
	var n int
	err := DB.QueryRow(`
		SELECT COUNT(*) FROM comment_likes
		WHERE Comment_ID = ? AND Comment_Like = 0
	`, commentID).Scan(&n)
	return n, err
}

