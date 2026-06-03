package controllers

import (
	"context"
	"time"

	"github.com/gauravjain98/magicStreamLearning/server/magicstreamserver/database"
	"github.com/gauravjain98/magicStreamLearning/server/magicstreamserver/models"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func GetRanking(client *mongo.Client, c *gin.Context) ([]models.Ranking, error) {
	var ranking []models.Ranking
	rankingCollection := database.OpenCollection("ranking", client)

	ctx, cancel := context.WithTimeout(c, 100*time.Second)
	defer cancel()

	cursor, err := rankingCollection.Find(ctx, bson.M{})

	if err != nil {
		return nil, err
	}

	defer cursor.Close(ctx)

	if err = cursor.All(ctx, &ranking); err != nil {
		return nil, err
	}
	return ranking, nil
}
