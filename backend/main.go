package main

import (
	"AI/router"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func init() {
	// 在所有包初始化之前加载 .env 文件
	if err := godotenv.Load("../.env"); err != nil {
		log.Println("Warning: .env file not found")
	}
}

func main() {
	r := gin.Default()
	router.BasicRouter(r)
	r.Run(":8080")
}
