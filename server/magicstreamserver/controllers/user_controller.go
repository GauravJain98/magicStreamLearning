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
	"go.mongodb.org/mongo-driver/v2/mongo"
	"golang.org/x/crypto/bcrypt"
)

func RegisterUser(client *mongo.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var user models.User

		if err := c.ShouldBindJSON(&user); err != nil {
			utils.ReturnAndLogError(c, http.StatusBadRequest, "Invalid input data", err)
			return
		}

		if err := validate.Struct(user); err != nil {
			utils.ReturnAndLogError(c, http.StatusBadRequest, "Data Validation failed", err)
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		userCollection := database.OpenCollection("users", client)
		count, err := userCollection.CountDocuments(ctx, bson.M{"email": user.Email})

		// TODO: MONGO allows multi insert of same email as no vaildation of uniquness on mongo end
		if err != nil {
			utils.ReturnAndLogError(c, http.StatusInternalServerError, "Failed to check existing user", err)
			return
		}
		if count > 0 {
			utils.ReturnAndLogError(c, http.StatusBadRequest, "User with Email already exists", nil)
			return
		}
		// Hash user password
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)

		if err != nil {
			utils.ReturnAndLogError(c, http.StatusInternalServerError, "Error in hashing the password", err)
			return
		}

		user.UserId = bson.NewObjectID().Hex()
		user.CreatedAt = time.Now()
		user.UpdatedAt = time.Now()

		user.Password = string(hashedPassword)
		result, err := userCollection.InsertOne(ctx, user)
		if err != nil {
			utils.ReturnAndLogError(c, http.StatusInternalServerError, "Failed to insert user", err)
			return
		}

		c.JSON(http.StatusCreated, result)

	}
}

func LoginUser(client *mongo.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var userLogin models.UserLogin
		var foundUser models.User

		if err := c.ShouldBindJSON(&userLogin); err != nil {
			utils.ReturnAndLogError(c, http.StatusBadRequest, "Invalid input data", err)
			return
		}

		if err := validate.Struct(userLogin); err != nil {
			utils.ReturnAndLogError(c, http.StatusBadRequest, "Data Validation failed", err)
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		userCollection := database.OpenCollection("users", client)
		if err := userCollection.FindOne(ctx, bson.M{"email": userLogin.Email}).Decode(&foundUser); err != nil {
			utils.ReturnAndLogError(c, http.StatusUnauthorized, "User not found", err)
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(foundUser.Password), []byte(userLogin.Password)); err != nil {
			utils.ReturnAndLogError(c, http.StatusUnauthorized, "Invalid email or password", err)
			return
		}
		token, refreshToken, err := utils.GenerateAllTokens(foundUser)
		if err != nil {
			utils.ReturnAndLogError(c, http.StatusInternalServerError, "Failed to generate token", err)
			return
		}

		updatedData := bson.M{
			"$set": bson.M{
				"token":         token,
				"refresh_token": refreshToken,
				"updated_at":    time.Now(),
			},
		}

		if _, err := userCollection.UpdateOne(ctx, bson.M{"user_id": foundUser.UserId}, updatedData); err != nil {
			utils.ReturnAndLogError(c, http.StatusInternalServerError, "Failed to update token", err)
			return
		}
		http.SetCookie(c.Writer, &http.Cookie{
			Name:     "access_token",
			Value:    token,
			Path:     "/",
			MaxAge:   int(24 * time.Hour),
			Secure:   true,
			HttpOnly: true,
			SameSite: http.SameSiteNoneMode,
		})
		http.SetCookie(c.Writer, &http.Cookie{
			Name:     "refresh_token",
			Value:    refreshToken,
			Path:     "/",
			MaxAge:   int(24 * time.Hour),
			Secure:   true,
			HttpOnly: true,
			SameSite: http.SameSiteNoneMode,
		})

		c.JSON(http.StatusOK, &models.LoginResponse{
			UserId:         foundUser.UserId,
			FirstName:      foundUser.FirstName,
			LastName:       foundUser.LastName,
			Email:          foundUser.Email,
			Role:           foundUser.Role,
			Token:          token,
			RefreshToken:   refreshToken,
			FavoriteGenres: foundUser.FavoriteGenres,
		})

	}
}

func LogoutHandler(client *mongo.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var UserLogout struct {
			UserId string `json:"user_id"`
		}

		if err := c.ShouldBindBodyWithJSON(&UserLogout); err != nil {
			utils.ReturnAndLogError(c, http.StatusBadRequest, "Invalid request payload", err)
			return
		}

		log.Println("Logout request from userId", UserLogout.UserId)

		if err := utils.UpdateAllTokens(UserLogout.UserId, "", "", client); err != nil {
			utils.ReturnAndLogError(c, http.StatusInternalServerError, "Error loggin out", err)
		}

		http.SetCookie(c.Writer, &http.Cookie{
			Name:     "access_token",
			Value:    "",
			Path:     "/",
			MaxAge:   -1,
			Secure:   true,
			HttpOnly: true,
			SameSite: http.SameSiteNoneMode,
		})
		http.SetCookie(c.Writer, &http.Cookie{
			Name:     "refresh_token",
			Value:    "",
			Path:     "/",
			MaxAge:   -1,
			Secure:   true,
			HttpOnly: true,
			SameSite: http.SameSiteNoneMode,
		})
		c.JSON(http.StatusOK, gin.H{"message": "Logged out successfully"})
	}
}
func RefreshTokenHandler(client *mongo.Client) gin.HandlerFunc {
	return func(c *gin.Context) {

		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		refreshToken, err := c.Cookie("refresh_token")

		if err != nil {
			utils.ReturnAndLogError(c, http.StatusUnauthorized, "Unable to retreive refresh token from cookie", err)
			return
		}

		claims, err := utils.ValidateRefreshToken(refreshToken)

		if err != nil {
			utils.ReturnAndLogError(c, http.StatusUnauthorized, "Invalid refresh token", err)
			return
		}
		var foundUser models.User

		token, refresh_token, err := utils.GenerateAllTokens(foundUser)
		if err != nil {
			utils.ReturnAndLogError(c, http.StatusInternalServerError, "Failed to generate token", err)
			return
		}

		updatedData := bson.M{
			"$set": bson.M{
				"token":         token,
				"refresh_token": refresh_token,
				"updated_at":    time.Now(),
			},
		}
		userCollection := database.OpenCollection("users", client)
		if err := userCollection.FindOne(ctx, bson.M{"user_id": claims.UserId}).Decode(&foundUser); err != nil {
			utils.ReturnAndLogError(c, http.StatusUnauthorized, "User not found", err)
			return
		}
		if _, err := userCollection.UpdateOne(ctx, bson.M{"user_id": foundUser.UserId}, updatedData); err != nil {
			utils.ReturnAndLogError(c, http.StatusInternalServerError, "Failed to update token", err)
			return
		}

		http.SetCookie(c.Writer, &http.Cookie{
			Name:     "access_token",
			Value:    token,
			Path:     "/",
			MaxAge:   int(24 * time.Hour),
			Secure:   true,
			HttpOnly: true,
			SameSite: http.SameSiteNoneMode,
		})
		http.SetCookie(c.Writer, &http.Cookie{
			Name:     "refresh_token",
			Value:    refreshToken,
			Path:     "/",
			MaxAge:   int(24 * time.Hour),
			Secure:   true,
			HttpOnly: true,
			SameSite: http.SameSiteNoneMode,
		})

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
