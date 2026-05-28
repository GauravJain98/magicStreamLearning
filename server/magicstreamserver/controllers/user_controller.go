package controllers

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gauravjain98/magicStreamLearning/server/magicstreamserver/database"
	"github.com/gauravjain98/magicStreamLearning/server/magicstreamserver/models"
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
