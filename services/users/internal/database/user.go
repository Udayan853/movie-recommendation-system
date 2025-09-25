package database

import (
	"fmt"
	"time"
	"context"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"github.com/Udayan853/movie-recommendation-system/services/users/internal/auth"
)

func (d *DBX) InsertUser(ctx context.Context, name string, email string, password string) (*User, error){
	hashedPassword, err := auth.HashPasswordWithCost(password, 10) 
	if err != nil{
		return nil, err
	}

	user := User{
		Name: name,
		Email: email,
		Password: hashedPassword,
		FollowsId: []bson.ObjectID{},
		MoviesLiked: []int32{},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	res, err := d.UserCollection.InsertOne(ctx, user)
	if err != nil{
		return nil, err
	}

	id, ok := res.InsertedID.(bson.ObjectID)
	if !ok{
		return nil, fmt.Errorf("Invalid object Id returned from database %v", res.InsertedID)
	}

	user.Id = id
	return &user, nil
}

func (d *DBX) GetUserByEmail(ctx context.Context, email string) (*User, error){
	res := d.UserCollection.FindOne(ctx, bson.M{ "email" : email })
	user := User{}
	if err := res.Decode(&user); err != nil{
		return nil, err
	}

	return &user, nil
}

func (d *DBX) GetUserByID(ctx context.Context, id string) (*User, error){
	objectId, err := toObjectId(id)
	if err != nil{
		return nil, err
	}

	res := d.UserCollection.FindOne(ctx, bson.M{ "_id" : objectId })
	user := User{}
	if err = res.Decode(&user); err != nil{
		return nil, err
	}

	return &user, nil
}

func (d *DBX) GetAllUsers(ctx context.Context, limit int64) ([]*User, error){
	opts := options.Find().SetLimit(limit)
	cursor, err := d.UserCollection.Find(ctx, bson.D{}, opts)
	if err != nil{
		return nil, err
	}
	defer cursor.Close(ctx)

	result := []*User{}

	for cursor.Next(ctx){
		usr := User{}
		if err = cursor.Decode(&usr); err != nil{
			return nil, err
		} 
		result = append(result, &usr)
	}

	return result, nil
}

func (d *DBX) LikeAMovie(ctx context.Context, userId string, movieId int32) bool{
	id, err := toObjectId(userId)
	if err != nil{
		return false
	}
	return d.addValueToUserField(ctx, id, "movies_liked", movieId)
}

func (d *DBX) FollowUser(ctx context.Context, userId string, followId string) bool{
	uid, err := toObjectId(userId)
	if err != nil{
		return false
	}
	fid, err := toObjectId(userId)
	if err != nil{
		return false
	}
	return d.addValueToUserField(ctx, uid, "follows_id", fid)
}

func (d *DBX) GetMoviesLikedByFriends(ctx context.Context, userId string) (map[string][]int32, error){
	id, err := toObjectId(userId)
	if err != nil{
		return nil, err
	}

	pipeline := buildMovieAggregationPipeline(id)
	cursor, err := d.UserCollection.Aggregate(ctx, pipeline)
	if err != nil{
		return nil, err
	}	

	movieIdsMap := map[string][]int32{}
	for cursor.Next(ctx){
		if err := cursor.Decode(movieIdsMap); err != nil{
			return nil, err
		}
	}

	return movieIdsMap, nil
}

func (d *DBX) addValueToUserField(ctx context.Context, userId bson.ObjectID, field string, value any) bool{
	result, err := d.UserCollection.UpdateByID(ctx, userId, bson.D{
		{"$addToSet", bson.M{ 
				field: value,
			}}})

	return err == nil && result.MatchedCount == 1 && result.MatchedCount == result.ModifiedCount
}

func buildMovieAggregationPipeline(id bson.ObjectID) mongo.Pipeline{
   pipeline := mongo.Pipeline{
        {{"$match", bson.M{
            "_id": id,
        }}},
        {{"$lookup", bson.M{
            "from":         "Users",
            "localField":   "follows_id",
            "foreignField": "_id",
            "as":           "followed_users",
        }}},
        {{"$project", bson.M{
            "_id": 0,
			"user_movies_liked": "$movies_liked",
            "friends_movies": bson.M{
                "$reduce": bson.M{
                    "input":        "$followed_users.movies_liked",
                    "initialValue": bson.A{},
                    "in": bson.M{
                        "$concatArrays": bson.A{"$$value", "$$this"},
                    },
                },
            },
        }}},
		{{"$project", bson.M{
			"_id": 0,
			"recommended_movies": bson.M{
				"$setDifference": bson.A{"$friends_movies", "$user_movies_liked"},
			},
		}}},
	}

	return pipeline
}

func toObjectId(id string) (bson.ObjectID, error){
	objectId, err := bson.ObjectIDFromHex(id)
	return objectId, err
}
