package main

import (
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type Account struct {
	ID      int
	Balance int
}

type Transaction struct {
	ID            int
	Amount        int
	FromAccountId int
	ToAccountId   int
}

func main() {
	//方法一：
	dsn := "root:lhzlx@tcp(127.0.0.1:3306)/swagger3?charset=utf8mb4&parseTime=True&loc=Local"
	db, _ := gorm.Open(mysql.Open(dsn), &gorm.Config{})

	// 设置转账金额
	acount := 100

	account1 := Account{ID: 1}
	account2 := Account{ID: 2}

	// 查询用户
	db.First(&account1)
	db.First(&account2)
	if account1.Balance > acount {
		db.Transaction(func(tx *gorm.DB) error {

			// 扣减金额
			if err := tx.Debug().Model(&account1).Updates(Account{Balance: account1.Balance - acount}).Error; err != nil {
				return err
			}
			// 增加金额
			if err := tx.Debug().Model(&account2).Updates(Account{Balance: account2.Balance + acount}).Error; err != nil {
				return err
			}
			// 写入记录
			transaction := Transaction{
				FromAccountId: account1.ID,
				ToAccountId:   account2.ID,
				Amount:        acount,
			}
			db.Create(&transaction)
			return nil
		})
	}
}
