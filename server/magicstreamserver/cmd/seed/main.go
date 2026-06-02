package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gauravjain98/magicStreamLearning/server/magicstreamserver/database"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type seedFile struct {
	collection string
	path       string
}

func main() {
	client := database.Connect()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	seedFiles := []seedFile{
		{collection: "genres", path: "genres.json"},
		{collection: "rankings", path: "rankings.json"},
		{collection: "users", path: "users.json"},
		{collection: "movies", path: "movies.json"},
	}

	for _, seedFile := range seedFiles {
		if err := seedCollection(ctx, seedFile, client); err != nil {
			log.Fatalf("failed to seed %s: %v", seedFile.collection, err)
		}
	}

	if err := client.Disconnect(ctx); err != nil {
		log.Fatalf("failed to disconnect from MongoDB: %v", err)
	}

	log.Println("Seed data inserted successfully")
}

func seedCollection(ctx context.Context, seedFile seedFile, client *mongo.Client) error {
	seedPath := filepath.Join("seedData", seedFile.path)
	contents, err := os.ReadFile(seedPath)
	if err != nil {
		return fmt.Errorf("read %s: %w", seedPath, err)
	}

	var documents []bson.M
	if err := bson.UnmarshalExtJSON(contents, false, &documents); err != nil {
		return fmt.Errorf("parse %s: %w", seedPath, err)
	}
	mapYouTubeIDToVideoURL(documents)

	collection := database.OpenCollection(seedFile.collection, client)
	if _, err := collection.DeleteMany(ctx, bson.M{}); err != nil {
		return fmt.Errorf("clear %s collection: %w", seedFile.collection, err)
	}

	if len(documents) == 0 {
		log.Printf("Skipped %s: no documents found", seedFile.collection)
		return nil
	}

	insertDocuments := make([]any, len(documents))
	for i, document := range documents {
		insertDocuments[i] = document
	}

	result, err := collection.InsertMany(ctx, insertDocuments)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return fmt.Errorf("duplicate key in %s collection: %w", seedFile.collection, err)
		}
		return fmt.Errorf("insert %s documents: %w", seedFile.collection, err)
	}

	log.Printf("Seeded %s with %d documents", seedFile.collection, len(result.InsertedIDs))
	return nil
}

func mapYouTubeIDToVideoURL(documents []bson.M) {
	for _, document := range documents {
		youtubeID, ok := document["youtube_id"]
		if !ok {
			continue
		}

		document["video_url"] = "https://youtube.com/" + strings.TrimPrefix(fmt.Sprint(youtubeID), "/")
		delete(document, "youtube_id")
	}
}
