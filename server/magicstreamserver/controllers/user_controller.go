package controllers

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gauravjain98/magicStreamLearning/server/magicstreamserver/database"
	"github.com/gauravjain98/magicStreamLearning/server/magicstreamserver/models"
	"github.com/gauravjain98/magicStreamLearning/server/magicstreamserver/utils"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"golang.org/x/crypto/bcrypt"
)

var userCollection = database.OpenCollection("users")

func returnAndLogError(c *gin.Context, code int, msg string, err error) {
	if err != nil {
		log.Print(msg, err)
		c.JSON(code, gin.H{"error": msg, "details": err.Error()})
	} else {
		log.Print(msg)
		c.JSON(code, gin.H{"error": msg})
	}
}

func RegisterUser() gin.HandlerFunc {
	return func(c *gin.Context) {
		var user models.User

		if err := c.ShouldBindJSON(&user); err != nil {
			returnAndLogError(c, http.StatusBadRequest, "Invalid input data", err)
			return
		}

		if err := validate.Struct(user); err != nil {
			returnAndLogError(c, http.StatusBadRequest, "Data Validation failed", err)
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		count, err := userCollection.CountDocuments(ctx, bson.M{"email": user.Email})

		// TODO: MONGO allows multi insert of same email as no vaildation of uniquness on mongo end
		if err != nil {
			returnAndLogError(c, http.StatusInternalServerError, "Failed to check existing user", err)
			return
		}
		if count > 0 {
			returnAndLogError(c, http.StatusBadRequest, "User with Email already exists", nil)
			return
		}
		// Hash user password
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)

		if err != nil {
			returnAndLogError(c, http.StatusInternalServerError, "Error in hashing the password", err)
			return
		}

		user.UserId = bson.NewObjectID().Hex()
		user.CreatedAt = time.Now()
		user.UpdatedAt = time.Now()

		user.Password = string(hashedPassword)
		result, err := userCollection.InsertOne(ctx, user)
		if err != nil {
			returnAndLogError(c, http.StatusInternalServerError, "Failed to insert user", err)
			return
		}

		c.JSON(http.StatusCreated, result)

	}
}

func LoginUser() gin.HandlerFunc {
	return func(c *gin.Context) {
		var userLogin models.UserLogin
		var foundUser models.User

		if err := c.ShouldBindJSON(&userLogin); err != nil {
			returnAndLogError(c, http.StatusBadRequest, "Invalid input data", err)
			return
		}

		if err := validate.Struct(userLogin); err != nil {
			returnAndLogError(c, http.StatusBadRequest, "Data Validation failed", err)
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		if err := userCollection.FindOne(ctx, bson.M{"email": userLogin.Email}).Decode(&foundUser); err != nil {
			returnAndLogError(c, http.StatusUnauthorized, "Invalid email or password", err)
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(foundUser.Password), []byte(userLogin.Password)); err != nil {
			returnAndLogError(c, http.StatusUnauthorized, "Invalid email or password", err)
			return
		}

		token, refresh_token, err := utils.GenerateAllTokens(foundUser)
		if err != nil {
			returnAndLogError(c, http.StatusInternalServerError, "Failed to generate token", err)
			return
		}

		updatedData := bson.M{
			"$set": bson.M{
				"token":         token,
				"refresh_token": refresh_token,
				"updated_at":    time.Now(),
			},
		}

		if _, err := userCollection.UpdateOne(ctx, bson.M{"user_id": foundUser.UserId}, updatedData); err != nil {
			returnAndLogError(c, http.StatusInternalServerError, "Failed to update token", err)
			return
		}

		c.JSON(http.StatusOK, &models.LoginResponse{
			UserId:         foundUser.UserId,
			FirstName:      foundUser.FirstName,
			LastName:       foundUser.LastName,
			Email:          foundUser.Email,
			Role:           foundUser.Role,
			Token:          token,
			RefreshToken:   refresh_token,
			FavoriteGenres: foundUser.FavoriteGenres,
		})

	}
}
