package controllers

import (
	"context"
	"net/http"
	"time"

	"github.com/gauravjain98/magicStreamLearning/server/magicstreamserver/database"
	"github.com/gauravjain98/magicStreamLearning/server/magicstreamserver/models"
	"github.com/gauravjain98/magicStreamLearning/server/magicstreamserver/utils"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func GetGenres(client *mongo.Client) gin.HandlerFunc {
	return func(c *gin.Context) {

		genreCollection := database.OpenCollection("genres", client)
		// WithTimeout is used to make sure resoures are freed up after the given time
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)

		// This will run once the function is completed
		defer cancel()

		var genre []models.Genre

		cursor, err := genreCollection.Find(ctx, bson.M{})

		defer cursor.Close(ctx)
		if err != nil {
			utils.ReturnAndLogError(c, http.StatusInternalServerError, "Failed to fetch genre", err)
		}
		if err = cursor.All(ctx, &genre); err != nil {
			utils.ReturnAndLogError(c, http.StatusInternalServerError, "Failed to decode genres", err)
		}
		c.JSON(http.StatusOK, genre)
	}
}
