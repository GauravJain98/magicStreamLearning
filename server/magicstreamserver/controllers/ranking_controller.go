package controllers

import (
	"context"
	"time"

	"github.com/gauravjain98/magicStreamLearning/server/magicstreamserver/database"
	"github.com/gauravjain98/magicStreamLearning/server/magicstreamserver/models"
	"go.mongodb.org/mongo-driver/v2/bson"
)

var rankingCollection = database.OpenCollection("ranking")

func GetRanking() ([]models.Ranking, error) {
	var ranking []models.Ranking

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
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
