package database

import (
	"log"
	"os"

	"github.com/gauravjain98/magicStreamLearning/server/magicstreamserver/utils"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func Connect() *mongo.Client {

	if err := godotenv.Load(".env"); err != nil {
		log.Println("Warning: unable to find a .env file")
	}

	utils.SECRET_KEY = os.Getenv("SECRET_KEY")

	if utils.SECRET_KEY == "" {
		log.Fatal("SECRET_KEY not set!")
	}

	utils.SECRET_REFRESH_KEY = os.Getenv("SECRET_REFRESH_KEY")

	if utils.SECRET_REFRESH_KEY == "" {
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
	return client
}

// := only work in funcs not at package level
var Client = Connect()

func OpenCollection(collectionName string) *mongo.Collection {
	err := godotenv.Load(".env")
	if err != nil {
		log.Println("Warning: unable to find a .env file")
	}

	databaseName := os.Getenv("DATABASE_NAME")

	log.Println("Database Name: ", databaseName)
	collection := Client.Database(databaseName).Collection(collectionName)

	// TODO: Should handle nil collection later
	return collection
}
