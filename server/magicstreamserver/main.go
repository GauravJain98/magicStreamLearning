package main

import (
	"fmt"

	"github.com/gauravjain98/magicStreamLearning/server/magicstreamserver/routes"
	"github.com/gin-gonic/gin"
)

func setupRouter() *gin.Engine {
	router := gin.Default()

	routes.SetupUnProtectedRoutes(router)
	routes.SetupProtectedRoutes(router)

	router.GET("/hello", func(c *gin.Context) {
		c.String(200, "Hello, Streamer")
	})

	return router
}

func main() {

	router := setupRouter()
	if err := router.Run(":8080"); err != nil {
		fmt.Println("Failed to start server", err)
	}
}
