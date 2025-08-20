package database

import (
	"time"
	"context"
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
	client, err := mongo.Connect(options.Client().ApplyURI(conf.MONGO_URL))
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

	conf.Logger.Info("[*] Database connection established")
	return &DBX{
		UserCollection: userCollection,
	}
}
