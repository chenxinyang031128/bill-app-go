package main

import (
	"log"

	"bill-app-go/internal/database"
	"bill-app-go/internal/handler"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file, using env vars")
	}

	// Init DB
	database.InitFromEnv()

	// Gin — only API, no static files
	r := gin.Default()

	// CORS: 允许前端 nginx Pod 跨域访问
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	handler.RegisterRoutes(r)
	// 静态资源
        r.Static("/css", "./web/css")
        r.Static("/js", "./web/js")

        // 首页
        r.StaticFile("/", "./web/index.html")

	port := "8080"
	log.Printf("bill-app API starting on :%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
