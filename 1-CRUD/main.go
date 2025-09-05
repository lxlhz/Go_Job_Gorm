package main

import (
	"fmt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type Student struct {
	ID    int
	Age   int
	Name  string
	Grade string
}

func main() {
	//方法一：
	dsn := "root:lhzlx@tcp(127.0.0.1:3306)/swagger3?charset=utf8mb4&parseTime=True&loc=Local"
	db, _ := gorm.Open(mysql.Open(dsn), &gorm.Config{})

	student := Student{}
	db.AutoMigrate(student)

	// 插入数据
	student = Student{
		Age:   20,
		Name:  "张三",
		Grade: "三年级",
	}
	db.Create(&student)

	// 查询所有年龄大于 18 岁的学生信息
	queryStudent := Student{}
	result := db.Where("age > ?", 18).Find(&queryStudent)
	fmt.Println("数量：", result.RowsAffected)

	// 姓名为 "张三" 的学生年级更新为 "四年级"
	db.Model(&Student{}).Where("name = ?", "张三").Update("grade", "四年级")

	// 删除年龄小于 15 岁的学生记录
	student = Student{
		Age:   12,
		Name:  "张三",
		Grade: "三年级",
	}
	db.Create(&student)
	db.Where("age < ?", 15).Delete(&Student{})
}
