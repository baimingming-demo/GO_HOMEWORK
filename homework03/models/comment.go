package models

import (
	"gorm.io/gorm"
)

type Comment struct {
	gorm.Model

	PostID  uint   `gorm:"not null;index"`
	UserID  uint   `gorm:"not null;index"`
	Content string `gorm:"type:text;not null"`

	// 所属文章
	Post Post `gorm:"foreignKey:PostID"`

	// 评论所属用户
	User User `gorm:"foreignKey:UserID"`
}

// AfterDelete AfterDelete：评论删除后，检查文章是否还有评论
func (c *Comment) AfterDelete(tx *gorm.DB) error {
	var count int64

	// 统计该文章剩余的评论数量
	if err := tx.Model(&Comment{}).
		Where("post_id = ?", c.PostID).
		Count(&count).Error; err != nil {
		return err
	}

	// 如果评论数量为0，更新文章评论状态
	if count == 0 {
		return tx.Model(&Post{}).
			Where("id = ?", c.PostID).
			Update("comment_status", "无评论").Error
	}

	return nil
}
