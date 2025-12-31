package main

import (
	"github.com/gin-gonic/gin"
)

func sayhello(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "hello world",
	})
}
func main() {
	r := gin.Default() //返回一个引擎
	r.GET("/hello", sayhello)
	err := r.Run(":8080")
	if err != nil {
		return
	}
}
