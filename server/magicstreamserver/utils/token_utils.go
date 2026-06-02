package utils

import (
	"errors"
	"log"
	"time"

	"github.com/gauravjain98/magicStreamLearning/server/magicstreamserver/models"
	"github.com/gin-gonic/gin"
	jwt "github.com/golang-jwt/jwt/v5"
)

type SignedDetails struct {
	UserId    string `bson:"user_id" json:"user_id"`
	FirstName string `bson:"first_name" json:"first_name" validate:"required,min=2,max=500"`
	LastName  string `bson:"last_name" json:"last_name" validate:"required,min=2,max=500"`
	Email     string `bson:"email" json:"email" validate:"required,email"`
	Role      string `bson:"role" json:"role" validate:"oneof=ADMIN USER"`
	jwt.RegisteredClaims
}

var SECRET_KEY string
var SECRET_REFRESH_KEY string

func GenerateAllTokens(user models.User) (string, string, error) {
	if SECRET_KEY == "" {
		log.Println("SECRET_KEY not set!")
	}
	if SECRET_REFRESH_KEY == "" {
		log.Println("SECRET_REFRESH_KEY not set!")
	}
	claims := &SignedDetails{
		Email:     user.Email,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Role:      user.Role,
		UserId:    user.UserId,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "MagicStream",
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
		},
	}
	// refresh_claims := &SignedDetails{
	// 	Email:     user.Email,
	// 	FirstName: user.FirstName,
	// 	LastName:  user.LastName,
	// 	Role:      user.Role,
	// 	UserId:    user.UserId,
	// 	RegisteredClaims: jwt.RegisteredClaims{
	// 		Issuer:    "MagicStream",
	// 		IssuedAt:  jwt.NewNumericDate(time.Now()),
	// 		ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * 7 * time.Hour)),
	// 	},
	// }
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	refresh_token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	refresh_signed_token, err := refresh_token.SignedString([]byte(SECRET_REFRESH_KEY))
	if err != nil {
		return "", "", err
	}

	signed_token, err := token.SignedString([]byte(SECRET_KEY))

	if err != nil {
		return "", "", err
	}

	return signed_token, refresh_signed_token, nil

}

// Extract the Authorization Header. It handles empty token and missing token
func GetAccessToken(c *gin.Context) (string, error) {

	authHeader := c.Request.Header.Get("Authorization")
	if authHeader == "" {
		return "", errors.New("Authorization Header is required")
	}

	tokenString := authHeader[len("Bearer "):]
	if tokenString == "" {
		return "", errors.New("Bearer token is required")
	}

	return tokenString, nil
}

func ValidateToken(tokenString string) (*SignedDetails, error) {
	claims := &SignedDetails{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(SECRET_KEY), nil
	})
	if err != nil {
		return nil, err
	}

	if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
		return nil, errors.New("token Signing Method incorrect")
	}

	if claims.ExpiresAt.Time.Before(time.Now()) {
		return nil, errors.New("token has expired")
	}

	return claims, nil
}

func GetUserIdFromContext(c *gin.Context) (string, error) {
	userId, exists := c.Get("userId")
	if !exists {
		return "", errors.New("userId does not exists in this context")
	}
	id, ok := userId.(string)
	if !ok {
		return "", errors.New("unable to retrieve userId")
	}
	return id, nil
}

func GetRoleFromContext(c *gin.Context) (string, error) {
	role, exists := c.Get("role")
	if !exists {
		return "", errors.New("role does not exists in this context")
	}
	memberRole, ok := role.(string)
	if !ok {
		return "", errors.New("unable to retrieve role")
	}
	return memberRole, nil
}
