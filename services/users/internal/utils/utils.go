package utils

import (
	"go.mongodb.org/mongo-driver/v2/mongo"
	"github.com/Udayan853/movie-recommendation-system/pkg/pb/users"
	"github.com/Udayan853/movie-recommendation-system/services/users/internal/database"
)

func ToPBUser(usr *database.User) *users.User{
	followsIdPB := make([]string, len(usr.FollowsId))
	for idx, follows := range usr.FollowsId{
		followsIdPB[idx] = follows.Hex()
	}

	result := users.User{
		Id: usr.Id.Hex(),
		Name: usr.Name,
		Email: usr.Email,
		MoviesLiked: usr.MoviesLiked,
		FollowsId: followsIdPB,
	}

	return &result
}

func IsDuplicateKey(err error) bool {
    if writeException, ok := err.(mongo.WriteException); ok {
        for _, we := range writeException.WriteErrors {
            if we.Code == 11000 {
                return true
            }
        }
    }
    return false
}
