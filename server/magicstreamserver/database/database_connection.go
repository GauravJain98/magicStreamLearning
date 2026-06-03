package database

import (
	"context"
	"log"
	"os"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var SECRET_KEY string
var SECRET_REFRESH_KEY string

func Connect() *mongo.Client {

	if err := godotenv.Load(".env"); err != nil {
		log.Println("Warning: unable to find a .env file")
	}

	SECRET_KEY = os.Getenv("SECRET_KEY")

	if SECRET_KEY == "" {
		log.Fatal("SECRET_KEY not set!")
	}

	SECRET_REFRESH_KEY = os.Getenv("SECRET_REFRESH_KEY")

	if SECRET_REFRESH_KEY == "" {
		log.Fatal("SECRET_REFRESH_KEY not set!")
	}

	MongoDBUri := os.Getenv("MONGODB_URI")
	if MongoDBUri == "" {
		log.Fatal("MONGODB_URI not set!")
	}
	log.Println("MongoDB URL: ", MongoDBUri)

	clientOptions := options.Client().ApplyURI(MongoDBUri)

	client, err := mongo.Connect(clientOptions)

	if err != nil {
		log.Fatal("Unable to connect to mongoDB", err)
	}

	if err := client.Ping(context.Background(), nil); err != nil {
		log.Fatal("Failed to reach database: %v", err)
	}

	return client
}

func OpenCollection(collectionName string, client *mongo.Client) *mongo.Collection {
	err := godotenv.Load(".env")
	if err != nil {
		log.Println("Warning: unable to find a .env file")
	}

	databaseName := os.Getenv("DATABASE_NAME")

	log.Println("Database Name: ", databaseName)
	collection := client.Database(databaseName).Collection(collectionName)

	// TODO: Should handle nil collection later
	return collection
}
