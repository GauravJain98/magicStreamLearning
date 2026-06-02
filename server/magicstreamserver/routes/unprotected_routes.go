package routes

import (
	"github.com/gauravjain98/magicStreamLearning/server/magicstreamserver/controllers"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func SetupUnProtectedRoutes(router *gin.Engine, client *mongo.Client) {
	router.GET("/movies", controllers.GetMovies(client))

	router.POST("/register/", controllers.RegisterUser(client))
	router.POST("/login/", controllers.LoginUser(client))

	router.GET("/genres", controllers.GetGenres(client))
	// TODO: move to a self user route
	router.POST("/logout", controllers.LogoutHandler(client))
	router.POST("/refresh", controllers.RefreshTokenHandler(client))
}
