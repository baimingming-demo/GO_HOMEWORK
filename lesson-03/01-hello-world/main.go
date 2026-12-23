package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	//创建Gin引擎实例
	//包含日志和恢复中间件
	r := gin.Default()

	//定义路由
	r.GET("/hello", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "hello world",
		})
	})

	//返回字符串响应
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, "pong")
	})

	//启动服务器，监听8080端口
	r.Run(":8080")
}
