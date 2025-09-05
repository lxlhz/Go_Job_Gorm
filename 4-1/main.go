package main

import (
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// User 用户模型
type User struct {
	ID       int
	Username string

	// 一对多关系
	Posts []Post
}

// Post 文章模型
type Post struct {
	ID      int
	Title   string
	Content string
	UserID  int

	// 一对多关系：一篇文章可以有多个评论
	Comments []Comment
}

// Comment 评论模型
type Comment struct {
	ID      int
	Content string
	PostID  int
}

func main() {
	dsn := "root:lhzlx@tcp(127.0.0.1:3306)/swagger3?charset=utf8mb4&parseTime=True&loc=Local"
	db, _ := gorm.Open(mysql.Open(dsn), &gorm.Config{})

	db.AutoMigrate(User{}, Post{}, Comment{})
}
