package utils

import (
	"log"
	"time"

	"github.com/gauravjain98/magicStreamLearning/server/magicstreamserver/models"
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
	refresh_claims := &SignedDetails{
		Email:     user.Email,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Role:      user.Role,
		UserId:    user.UserId,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "MagicStream",
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * 7 * time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	refresh_token := jwt.NewWithClaims(jwt.SigningMethodHS256, refresh_claims)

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
