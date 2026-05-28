package main

import (
	"fmt"

	"github.com/gauravjain98/magicStreamLearning/server/magicstreamserver/controllers"
	"github.com/gin-gonic/gin"
)

func main() {

	router := gin.Default()

	router.GET("/hello", func(c *gin.Context) {
		c.String(200, "Hello, Streamer")
	})

	router.GET("/movies", controllers.GetMovies())
	router.GET("/movie/:imdb_id", controllers.GetMovie())
	router.POST("/movie/", controllers.AddMovie())

	router.POST("/register/", controllers.RegisterUser())
	router.POST("/login/", controllers.LoginUser())

	if err := router.Run(":8080"); err != nil {
		fmt.Println("Failed to start server", err)
	}
}
