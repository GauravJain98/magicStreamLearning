package controllers

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gauravjain98/magicStreamLearning/server/magicstreamserver/database"
	"github.com/gauravjain98/magicStreamLearning/server/magicstreamserver/models"
	"github.com/gauravjain98/magicStreamLearning/server/magicstreamserver/utils"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/joho/godotenv"
	"github.com/tmc/langchaingo/llms/openai"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var validate = validator.New()

func GetMovies(client *mongo.Client) gin.HandlerFunc {
	return func(c *gin.Context) {

		movieCollection := database.OpenCollection("movies", client)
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

func GetMovie(client *mongo.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		// WithTimeout is used to make sure resoures are freed up after the given time
		movieCollection := database.OpenCollection("movies", client)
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

func AddMovie(client *mongo.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		movieCollection := database.OpenCollection("movies", client)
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

func AdminReviewUpdate(client *mongo.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, err := utils.GetRoleFromContext(c)

		if err != nil {
			utils.ReturnAndLogError(c, http.StatusBadRequest, "Role not found in context", err)
			return
		}

		if role != "ADMIN" {
			utils.ReturnAndLogError(c, http.StatusUnauthorized, "User not allowed to use this route", nil)
			return
		}
		// TODO: add a way to config using routers and middleware

		imdb_id := c.Param("imdb_id")

		if imdb_id == "" {
			utils.ReturnAndLogError(c, http.StatusBadRequest, "imdb_id required", nil)
			return
		}

		var req struct {
			AdminReview string `json:"admin_review"`
		}

		if err := c.ShouldBind(&req); err != nil {
			utils.ReturnAndLogError(c, http.StatusBadRequest, "Invalid request body", err)
			return
		}

		sentiment, rankingValue, err := GetReviewRanking(req.AdminReview, client)
		if err != nil {
			utils.ReturnAndLogError(c, http.StatusInternalServerError, "Error getting review ranking", err)
			return
		}

		filter := bson.M{"imdb_id": imdb_id}

		update := bson.M{
			"$set": bson.M{
				"admin_review": req.AdminReview,
				"ranking": bson.M{
					"ranking_value": rankingValue,
					"ranking_name":  sentiment,
				},
			},
		}

		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		movieCollection := database.OpenCollection("movies", client)
		result, err := movieCollection.UpdateOne(ctx, filter, update)

		if err != nil {
			utils.ReturnAndLogError(c, http.StatusInternalServerError, "Error updating movie", err)
			return
		}

		if result.MatchedCount == 0 {
			utils.ReturnAndLogError(c, http.StatusNotFound, "Movie not found", err)
			return
		}

		var updatedMovie models.Movie
		err = movieCollection.FindOne(ctx, filter).Decode(&updatedMovie)

		if err != nil {
			utils.ReturnAndLogError(c, http.StatusInternalServerError, err.Error(), nil)
			return
		}

		resp := struct {
			RankingName string `json:"ranking_name"`
			AdminReview string `json:"admin_review"`
		}{
			RankingName: updatedMovie.Ranking.RankingName,
			AdminReview: updatedMovie.AdminReview,
		}

		c.JSON(http.StatusOK, resp)
	}
}

func GetReviewRanking(admin_review string, client *mongo.Client) (string, int, error) {
	ranking, err := GetRanking(client)

	if err != nil {
		return "", 999, err
	}
	sentimentDelimited := ""
	delimiter := ","
	for _, ranking := range ranking {
		if ranking.RankingValue != 999 {
			sentimentDelimited = sentimentDelimited + ranking.RankingName + delimiter
		}
	}
	sentimentDelimited = strings.TrimSuffix(sentimentDelimited, delimiter)

	if err := godotenv.Load(".env"); err != nil {
		log.Println("Warning: unable to find a .env file")
	}

	openai_api_key := os.Getenv("OPENAI_API_KEY")

	if openai_api_key == "" {
		return "", 999, errors.New("openai_api_key not set!")
	}

	llm, err := openai.New(
		openai.WithToken(openai_api_key),
		openai.WithBaseURL("https://openrouter.ai/api/v1/"),
		openai.WithModel("deepseek/deepseek-v4-pro"))
	if err != nil {
		return "", 999, err
	}

	base_prompt_template := os.Getenv("BASE_PROMPT_TEMPLATE")

	if base_prompt_template == "" {
		return "", 999, errors.New("BASE_PROMPT_TEMPLATE not set!")
	}

	base_promt := strings.Replace(base_prompt_template, "{ranking}", sentimentDelimited, 1)
	// Create a context
	ctx := context.Background()

	// Send a message to the LLM
	response, err := llm.Call(ctx, base_promt+admin_review)
	if err != nil {
		return "", 999, err
	}

	var rankingValue int
	for _, ranking := range ranking {
		if ranking.RankingName == response {
			rankingValue = ranking.RankingValue
			break
		}
	}
	// TODO handle ai not giving correct response

	return response, rankingValue, nil
}

func GetRecommendedMovies(client *mongo.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		userId, err := utils.GetUserIdFromContext(c)
		if err != nil {
			utils.ReturnAndLogError(c, http.StatusBadRequest, "UserId not found in context", err)
			return
		}

		favouriteGenres, err := GetUsersFavouriteGenres(userId, client)

		if err != nil {
			utils.ReturnAndLogError(c, http.StatusInternalServerError, "Error getting user favourite genres", err)
			return
		}

		if err := godotenv.Load(".env"); err != nil {
			log.Println("Warning: unable to find a .env file")
		}

		recommendedMovieLimitValue := 5
		if recommendedMovieLimitValueStr := os.Getenv("RECOMMENDED_MOVIE_LIMIT_VALUE"); recommendedMovieLimitValueStr != "" {
			recommendedMovieLimitValue, err = strconv.Atoi(recommendedMovieLimitValueStr)
			if err != nil {
				recommendedMovieLimitValue = 5
			}
		}

		opts := options.Find()

		opts.SetSort(bson.D{{Key: "ranking.ranking_value", Value: 1}})

		opts.SetLimit(int64(recommendedMovieLimitValue))

		filter := bson.M{"genre.genre_name": bson.M{"$in": favouriteGenres}}

		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()
		movieCollection := database.OpenCollection("movies", client)
		cursor, err := movieCollection.Find(ctx, filter, opts)

		if err != nil {
			utils.ReturnAndLogError(c, http.StatusInternalServerError, "Error fetching recommended movies", err)
			return
		}
		defer cursor.Close(ctx)

		var recommendedMovies []models.Movie

		if err := cursor.All(ctx, &recommendedMovies); err != nil {
			utils.ReturnAndLogError(c, http.StatusInternalServerError, "Error fetching recommended movies", err)
			return
		}

		c.JSON(http.StatusOK, recommendedMovies)
	}
}

func GetUsersFavouriteGenres(userId string, client *mongo.Client) ([]string, error) {
	// TALK TO opencode as i think this can be better that the result
	//  of the project can be set in a object which we can use and or
	// a differnt query to make things more effiicnet
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
	defer cancel()

	filter := bson.M{"user_id": userId}

	// Only get favourite_genres.genre_name and nothing else from the user option
	projection := bson.M{
		"favourite_genres.genre_name": 1,
		"_id":                         0,
	}

	var result bson.M
	opts := options.FindOne().SetProjection(projection)
	userCollection := database.OpenCollection("users", client)
	if err := userCollection.FindOne(ctx, filter, opts).Decode(&result); err != nil {
		if err == mongo.ErrNoDocuments {
			return []string{}, errors.New("User not found")
		}
	}

	favouriteGenresArray, ok := result["favourite_genres"].(bson.A)
	if !ok {
		return []string{}, errors.New("unable to retreieve favourite genres of user")
	}

	var genreNames []string
	for _, item := range favouriteGenresArray {
		if genreMap, ok := item.(bson.D); ok {
			for _, elem := range genreMap {
				if elem.Key == "genre_name" {
					if name, ok := elem.Value.(string); ok {
						genreNames = append(genreNames, name)
					}
				}
			}
		}
	}
	return genreNames, nil
}
