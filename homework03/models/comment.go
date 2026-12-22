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

// AfterCreate 创建评论后，将文章状态设置为有评论
func (c *Comment) AfterCreate(tx *gorm.DB) error {
	return tx.Model(&Post{}).
		Where("id = ?", c.PostID).
		UpdateColumn("comment_status", "有评论").Error
}

// AfterDelete AfterDelete：评论删除后，检查文章是否还有评论
func (c *Comment) AfterDelete(tx *gorm.DB) error {
	// 单条删除：PostID 正常
	if c.PostID != 0 {
		return updatePostCommentStatus(tx, c.PostID)
	}

	// 批量删除：GORM 可能传入零值接收者
	// 对所有当前标记为有评论的文章进行状态校正
	return tx.Model(&Post{}).
		Where("comment_status = ?", "有评论").
		Where(`
            NOT EXISTS (
                SELECT 1 FROM comments
                WHERE comments.post_id = posts.id
                AND comments.deleted_at IS NULL
            )
        `).
		UpdateColumn("comment_status", "无评论").Error
}

func updatePostCommentStatus(tx *gorm.DB, postID uint) error {
	var count int64

	if err := tx.Model(&Comment{}).
		Where("post_id = ?", postID).
		Count(&count).Error; err != nil {
		return err
	}

	status := "无评论"
	if count > 0 {
		status = "有评论"
	}

	return tx.Model(&Post{}).
		Where("id = ?", postID).
		UpdateColumn("comment_status", status).Error
}
