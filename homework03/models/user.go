package models

import (
	"gorm.io/gorm"
)

type User struct {
	gorm.Model

	Name      string `gorm:"size:100;not null"`
	Email     string `gorm:"size:255;uniqueIndex;not null"`
	PostCount int64  `gorm:"default:0"`

	// 一对多：一个用户拥有多篇文章
	Posts []Post `gorm:"foreignKey:UserID"`
}
