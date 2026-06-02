package routes

import (
	"github.com/gauravjain98/magicStreamLearning/server/magicstreamserver/controllers"
	"github.com/gauravjain98/magicStreamLearning/server/magicstreamserver/middleware"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func SetupProtectedRoutes(router *gin.Engine, client *mongo.Client) {
	router.Use(middleware.AuthMiddleware())

	router.GET("/movie/:imdb_id", controllers.GetMovie(client))
	router.POST("/movie/", controllers.AddMovie(client))
	router.PATCH("/movie/:imdb_id", controllers.AdminReviewUpdate(client))

	router.GET("/movies/recommended", controllers.GetRecommendedMovies(client))
}
