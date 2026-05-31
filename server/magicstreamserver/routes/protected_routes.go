package routes

import (
	"github.com/gauravjain98/magicStreamLearning/server/magicstreamserver/controllers"
	"github.com/gauravjain98/magicStreamLearning/server/magicstreamserver/middleware"
	"github.com/gin-gonic/gin"
)

func SetupProtectedRoutes(router *gin.Engine) {
	router.Use(middleware.AuthMiddleware())

	router.GET("/movie/:imdb_id", controllers.GetMovie())
	router.POST("/movie/", controllers.AddMovie())
	router.PATCH("/movie/:imdb_id", controllers.AdminReviewUpdate())

	router.GET("/movies/recommended", controllers.GetRecommendedMovies())
}
