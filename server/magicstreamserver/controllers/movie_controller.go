package controllers

import (
	"context"
	"net/http"
	"time"

	"github.com/gauravjain98/magicStreamLearning/server/magicstreamserver/database"
	"github.com/gauravjain98/magicStreamLearning/server/magicstreamserver/models"
	"github.com/gauravjain98/magicStreamLearning/server/magicstreamserver/utils"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.mongodb.org/mongo-driver/v2/bson"
)

var movieCollection = database.OpenCollection("movies")
var validate = validator.New()

func GetMovies() gin.HandlerFunc {
	return func(c *gin.Context) {

		// WithTimeout is used to make sure resoures are freed up after the given time
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)

		// This will run once the function is completed
		defer cancel()

		var movies []models.Movie

		cursor, err := movieCollection.Find(ctx, bson.M{})

		defer cursor.Close(ctx)
		if err != nil {
			utils.ReturnAndLogError(c, http.StatusInternalServerError, "Failed to fetch movies", err)
		}
		if err = cursor.All(ctx, &movies); err != nil {
			utils.ReturnAndLogError(c, http.StatusInternalServerError, "Failed to decode movies", err)
		}
		c.JSON(http.StatusOK, movies)
	}
}

func GetMovie() gin.HandlerFunc {
	return func(c *gin.Context) {
		// WithTimeout is used to make sure resoures are freed up after the given time
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)

		// This will run once the function is completed
		defer cancel()

		imdb_id := c.Param("imdb_id")

		if imdb_id == "" {
			utils.ReturnAndLogError(c, http.StatusBadRequest, "imdb_id is required", nil)
			return
		}
		var movie models.Movie

		err := movieCollection.FindOne(ctx, bson.M{"imdb_id": imdb_id}).Decode(&movie)

		if err != nil {
			utils.ReturnAndLogError(c, http.StatusNotFound, "Movie not found", nil)
			return
		}

		c.JSON(http.StatusOK, movie)

	}
}

func AddMovie() gin.HandlerFunc {
	return func(c *gin.Context) {
		// WithTimeout is used to make sure resoures are freed up after the given time
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)

		// This will run once the function is completed
		defer cancel()

		var movie models.Movie
		// should bind json puts the whole post data to the object it does the validation
		if err := c.ShouldBindJSON(&movie); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input", "details": err.Error()})
			return
		}
		if err := validate.Struct(movie); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Validation failed", "details": err.Error()})
			return
		}

		result, err := movieCollection.InsertOne(ctx, movie)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add movie", "details": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, result)

	}
}
