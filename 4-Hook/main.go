package main

import (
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

func (p *Post) BeforeCreate(tx *gorm.DB) (err error) {
	fmt.Println("触发了Post的钩子函数")
	return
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

func (c *Comment) AfterDelete(tx *gorm.DB) (err error) {
	fmt.Println("触发了Comment的钩子函数，文章Id:", c.PostID)
	postResult := PostResult{}
	tx.Debug().Model(&Comment{}).Select("post_id", "count(*) as total").Where("post_id = ?", c.PostID).Group("post_id").Find(&postResult)
	if postResult.Total == 0 {
		tx.Model(&Post{}).Where("id = ?", c.PostID).Update("content", "无评论")
	}
	return
}

func main() {
	dsn := "root:lhzlx@tcp(127.0.0.1:3306)/swagger3?charset=utf8mb4&parseTime=True&loc=Local"
	db, _ := gorm.Open(mysql.Open(dsn), &gorm.Config{})

	// 新增
	post := Post{}
	db.Create(post)

	// 删除
	c := Comment{ID: 1}
	db.Debug().First(&c)
	db.Debug().Delete(&c)
}
