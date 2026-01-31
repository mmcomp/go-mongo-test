package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
	"github.com/mmcomp/go-mongo-test/db"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

func main() {
	godotenv.Load()

	mongoPort, err := strconv.Atoi(os.Getenv("MONGO_PORT"))
	if err != nil {
		panic(err)
	}
	mongoHost := os.Getenv("MONGO_HOST")
	mongoUsername := os.Getenv("MONGO_USERNAME")
	mongoPassword := os.Getenv("MONGO_PASSWORD")
	mongoDb := os.Getenv("MONGO_DB")
	client, err := db.GetMongoClient(mongoHost, mongoUsername, mongoPassword, mongoDb, mongoPort)
	if err != nil {
		panic(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err = client.Ping(ctx, readpref.Primary())
	if err != nil {
		panic(err)
	}

	collection := client.Database("test").Collection("test")

	// res, err := collection.InsertOne(ctx, bson.D{{Key: "name", Value: "pi"}, {Key: "value", Value: 3.14159}})
	// if err != nil {
	// 	panic(err)
	// }
	// id := res.InsertedID.(bson.ObjectID)
	// fmt.Println("InsertedID: ", id.Hex())

	var result struct {
		Value float64
	}

	filter := bson.D{{Key: "name", Value: "pi"}}

	cur, err := collection.Find(ctx, filter)
	if err != nil {
		log.Fatal(err)
	}

	defer cur.Close(ctx)
	for cur.Next(ctx) {
		if err := cur.Decode(&result); err != nil {
			log.Fatal(err)
		}

		fmt.Println(result)
	}

	if err := cur.Err(); err != nil {
		log.Fatal(err)
	}

	defer func() {
		if err := client.Disconnect(ctx); err != nil {
			panic(err)
		}
	}()
}
