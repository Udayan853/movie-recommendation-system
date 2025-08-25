package database

import (
	"time"
	"context"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
	"github.com/Udayan853/movie-recommendation-system/services/users/internal/config"
)

type DBX struct{
	UserCollection *mongo.Collection
}

func New(conf *config.Config) *DBX{
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	dbUri := "mongodb://" + conf.MONGO_USERNAME + ":" + conf.MONGO_PASSWORD + "@" + conf.MONGO_HOST + ":" + conf.MONGO_PORT
	client, err := mongo.Connect(options.Client().ApplyURI(dbUri))
	if err != nil{
		panic(err)
	}

	if err := client.Ping(ctx, readpref.Primary()); err != nil{
		panic(err)
	}

	userCollection := client.Database("Users").Collection("Users")
	if err != nil{
		panic(err)
	}

	err = createIndexOnEmail(ctx, userCollection)
	if err != nil{
		panic(err)
	}

	conf.Logger.Info("[*] Database connection established")
	return &DBX{
		UserCollection: userCollection,
	}
}

func createIndexOnEmail(ctx context.Context, userCollection *mongo.Collection) error{
	indexModel := mongo.IndexModel{
		Keys: bson.M{"email" : 1},
		Options: options.Index().SetUnique(true),
	}

	_, err := userCollection.Indexes().CreateOne(ctx, indexModel)
	return err
}
