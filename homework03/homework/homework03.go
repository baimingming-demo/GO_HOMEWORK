package main

import (
	"fmt"
	"log"
	"path/filepath"
	"runtime"

	"github.com/baimingming-demo/GO_HOMEWORK/homework03/config"
	"github.com/baimingming-demo/GO_HOMEWORK/homework03/models"
	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
)

func main() {
	//加载环境变量,初始化数据库
	_, currentFile, _, ok := runtime.Caller(0)
	if !ok {
		return
	}

	homeworkDir := filepath.Dir(currentFile)
	examplesDir := filepath.Dir(homeworkDir)

	envPath := filepath.Join(examplesDir, ".env")
	if err := godotenv.Load(envPath); err != nil {
		logrus.Warn("No .env file found, using system environment variables")
	}

	logrus.SetFormatter(&logrus.JSONFormatter{})
	logrus.Infof("Starting database migration...")

	config.InitDatabase()
	db := config.GetDB()

	//创建用户
	user := models.User{
		Name:  "Alice",
		Email: "alice@test.com",
	}

	if err := db.Create(&user).Error; err != nil {
		log.Fatal(err)
	}

	//创建文章
	post := models.Post{
		UserID:  user.ID,
		Title:   "GORM学习笔记",
		Content: "学习GORM基础",
	}
	if err := db.Create(&post).Error; err != nil {
		log.Fatal(err)
	}

	//创建评论
	comment := models.Comment{
		UserID:  user.ID,
		PostID:  post.ID,
		Content: "写的不错",
	}

	if err := db.Create(&comment).Error; err != nil {
		log.Fatal(err)
	}

	//查询用户文章和评论
	var posts []models.Post

	err := db.Preload("Comments").Where("user_id = ?", user.ID).Find(&posts).Error
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("用户文章及评论")

	for _, p := range posts {
		fmt.Println("文章：", p.Title)
		for _, c := range p.Comments {
			fmt.Println("评论：", c.Content)
		}
	}

	//查询评论最多的文章
	var result models.PostCommentCount
	err = db.Model(&models.Post{}).
		Select("posts.*, COUNT(comments.id) AS comment_count").
		Joins("LEFT JOIN comments ON posts.id = comments.post_id AND comments.deleted_at IS NULL").
		Group("posts.id").
		Order("comment_count DESC").
		First(&result).Error
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("评论最多的文章：", result.Title)
	fmt.Println("评论数量：", result.CommentCount)

	//测试AfterDelete
	if err := db.Delete(&comment).Error; err != nil {
		log.Fatal(err)
	}
	fmt.Println("评论删除成功")
}
