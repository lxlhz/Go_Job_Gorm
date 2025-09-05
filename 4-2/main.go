package main

import (
	"encoding/json"
	"fmt"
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
	ID      int    `json:"id"`
	Title   string `json:"title"`
	Content string `json:"content"`
	UserID  int    `json:"userId"`

	// 一对多关系：一篇文章可以有多个评论
	Comments []Comment
}

// Comment 评论模型
type Comment struct {
	ID      int    `json:"id"`
	Content string `json:"content"`
	PostID  int    `json:"postId"`
}

// 查询评论最多的文章
type PostResult struct {
	PostID int
	Total  int
}

func main() {
	dsn := "root:lhzlx@tcp(127.0.0.1:3306)/swagger3?charset=utf8mb4&parseTime=True&loc=Local"
	db, _ := gorm.Open(mysql.Open(dsn), &gorm.Config{})

	post := []Post{}
	db.Where("user_id = ?", 1).
		Preload("Comments").
		Find(&post)
	marshal, err := json.Marshal(post)
	if err != nil {
		return

	}
	fmt.Println(string(marshal))

	// 查询批量最多的文章
	postResult := PostResult{}
	db.Model(&Comment{}).Select("post_id", "count(*) as total").Group("post_id").Order("total desc").First(&postResult)
	db.Model(&Post{ID: postResult.PostID}).First(&post)
	fmt.Println(post)
}
