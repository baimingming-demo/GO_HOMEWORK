package main

import (
	"errors"
	"fmt"
	"log"

	"github.com/baimingming-demo/GO_HOMEWORK/homework03/config"
	"github.com/baimingming-demo/GO_HOMEWORK/homework03/models"
	"gorm.io/gorm"
)

func main() {

	// 1. 初始化数据库
	if err := config.InitDatabase(); err != nil {
		log.Fatalf("database initialization failed: %v", err)
	}

	// 2. 获取数据库连接
	db := config.GetDB()

	// 3. 执行业务逻辑
	if err := Run(db); err != nil {
		log.Printf("homework03 execution failed: %v", err)
		return
	}

	// 4. 程序执行完成
	fmt.Println("\nHomework03 executed successfully!")

	err := Run(db)
	if err != nil {
		log.Printf("homework03 execution failed: %v", err)
	}
}

func SeedUser(db *gorm.DB) (models.User, error) {
	var user models.User

	err := db.Where(
		"email = ?",
		"alice@test.com",
	).FirstOrCreate(&user, models.User{
		Name:  "Alice",
		Email: "alice@test.com",
	}).Error

	return user, err
}

func SeedPost(db *gorm.DB, userID uint) (models.Post, error) {
	var post models.Post

	err := db.Where(
		"user_id = ? AND title = ?",
		userID,
		"GORM学习笔记",
	).FirstOrCreate(&post, models.Post{
		UserID:  userID,
		Title:   "GORM学习笔记",
		Content: "学习GORM关联查询和钩子函数",
	}).Error

	return post, err
}

func SeedComment(db *gorm.DB, postID, userID uint) (models.Comment, error) {
	var comment models.Comment

	err := db.Where(
		"post_id = ? AND user_id = ? AND content = ?",
		postID,
		userID,
		"写得不错",
	).FirstOrCreate(&comment, models.Comment{
		PostID:  postID,
		UserID:  userID,
		Content: "写得不错",
	}).Error

	return comment, err
}

func SeedData(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {

		user, err := SeedUser(tx)
		if err != nil {
			return err
		}

		post, err := SeedPost(tx, user.ID)
		if err != nil {
			return err
		}

		_, err = SeedComment(tx, post.ID, user.ID)
		if err != nil {
			return err
		}

		return nil
	})
}

type PostCommentCount struct {
	models.Post
	CommentCount int64 `gorm:"column:comment_count"`
}

func QueryMostCommentedPost(db *gorm.DB) error {
	var result PostCommentCount

	err := db.Model(&models.Post{}).
		Select("posts.*, COUNT(comments.id) AS comment_count").
		Joins(`
            LEFT JOIN comments
            ON posts.id = comments.post_id
            AND comments.deleted_at IS NULL
        `).
		Group("posts.id").
		Order("comment_count DESC").
		Order("posts.id ASC").
		First(&result).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		fmt.Println("当前没有文章，暂时无法统计")
		return nil
	}

	if err != nil {
		return err
	}

	fmt.Println("评论最多的文章：", result.Title)
	fmt.Println("评论数量：", result.CommentCount)

	return nil
}

func DeleteComment(db *gorm.DB, commentID uint) error {
	var comment models.Comment

	if err := db.First(&comment, commentID).Error; err != nil {
		return err
	}

	var post models.Post

	if err := db.First(&post, comment.PostID).Error; err != nil {
		return err
	}

	fmt.Println("删除前评论状态：", post.CommentStatus)

	if err := db.Delete(&comment).Error; err != nil {
		return err
	}

	if err := db.First(&post, comment.PostID).Error; err != nil {
		return err
	}

	fmt.Println("删除后评论状态：", post.CommentStatus)

	return nil
}

// Run 执行业务流程
func Run(db *gorm.DB) error {

	// 1. 初始化演示数据
	if err := SeedData(db); err != nil {
		return fmt.Errorf("seed data: %w", err)
	}

	// 2. 获取用户
	var user models.User

	if err := db.Where(
		"email = ?",
		"alice@test.com",
	).First(&user).Error; err != nil {
		return fmt.Errorf("find user: %w", err)
	}

	// 3. 查询用户文章及评论
	if err := QueryUserPosts(db, user.ID); err != nil {
		return err
	}

	// 4. 查询评论最多的文章
	if err := QueryMostCommentedPost(db); err != nil {
		return err
	}

	return nil
}

// QueryUserPosts 查询用户文章及评论
func QueryUserPosts(db *gorm.DB, userID uint) error {
	var posts []models.Post

	err := db.
		Preload("Comments").
		Where("user_id = ?", userID).
		Find(&posts).Error

	if err != nil {
		return fmt.Errorf("query user posts: %w", err)
	}

	if len(posts) == 0 {
		fmt.Println("该用户暂时没有文章")
		return nil
	}

	fmt.Println("\n========== 用户文章及评论 ==========")

	for _, post := range posts {
		fmt.Println("文章标题：", post.Title)
		fmt.Println("文章内容：", post.Content)
		fmt.Println("评论状态：", post.CommentStatus)

		if len(post.Comments) == 0 {
			fmt.Println("暂无评论")
		}

		for _, comment := range post.Comments {
			fmt.Println("评论内容：", comment.Content)
		}

		fmt.Println("--------------------------------")
	}

	return nil
}
