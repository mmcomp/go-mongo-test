package db

import (
	"fmt"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func getMongoClientOptions(host, username, password, db string, port int) *options.ClientOptions {
	option := options.Client().ApplyURI(fmt.Sprintf("mongodb://%s:%d/%s", host, port, db))
	if username != "" && password != "" {
		option.SetAuth(options.Credential{
			Username: username,
			Password: password,
		})
	}
	return option
}

func GetMongoClient(host, username, password, db string, port int) (*mongo.Client, error) {
	option := getMongoClientOptions(host, username, password, db, port)
	return mongo.Connect(option)
}
