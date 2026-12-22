package models

import (
	"gorm.io/gorm"
)

type Post struct {
	gorm.Model

	UserID        uint   `gorm:"not null;index"`
	Title         string `gorm:"size:200;not null"`
	Content       string `gorm:"type:text"`
	CommentStatus string `gorm:"size:20;default:无评论"`

	// 所属用户
	User User `gorm:"foreignKey:UserID"`

	// 一对多：一篇文章拥有多条评论
	Comments []Comment `gorm:"foreignKey:PostID"`
}

// AfterCreate AfterCreate：文章创建成功后，更新用户文章数量
func (p *Post) AfterCreate(tx *gorm.DB) error {
	return tx.Model(&User{}).
		Where("id = ?", p.UserID).
		UpdateColumn("post_count", gorm.Expr("post_count + ?", 1)).Error
}

func (p *Post) AfterDelete(tx *gorm.DB) error {
	if p.UserID == 0 {
		return nil
	}

	return tx.Model(&User{}).
		Where("id = ?", p.UserID).
		Where("post_count > 0").
		UpdateColumn(
			"post_count",
			gorm.Expr("post_count - ?", 1),
		).Error
}
