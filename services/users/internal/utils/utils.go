package utils

import (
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
