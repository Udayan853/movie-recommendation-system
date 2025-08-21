package handlers

import (
	"context"
	"github.com/Udayan853/movie-recommendation-system/pkg/pb/users"
	"github.com/Udayan853/movie-recommendation-system/pkg/pb/movies"
	"github.com/Udayan853/movie-recommendation-system/pkg/pb/recommendation"
	"github.com/Udayan853/movie-recommendation-system/services/recommendation/internal/config"
)

type RecommendationServiceImplementation struct{
	Conf *config.Config
	uClient users.UserServiceClient 
	mClient movies.MoviesServiceClient
	recommendation.UnimplementedRecommendationServiceServer
}

func (r *RecommendationServiceImplementation) GetRecommendation(ctx context.Context, req *recommendation.GetRecommendationForUserRequest) (*recommendation.GetRecommendationForUserResponse, error){
	likedMovies, err := r.uClient.GetMoviesLikedByFriends(ctx, &users.GetMoviesLikedByFriendsRequest{
		Id: req.GetId(),
	})
	if err != nil{
		return nil, err
	}

	allMovies := likedMovies.GetMovieIds()	
	if len(allMovies) > 15{
		allMovies = allMovies[:15]
	}

	recommendedMovies, err := r.mClient.GetAllMoviesByIds(ctx, &movies.GetAllMoviesByIdsRequest{
		Ids: allMovies,
	})

	if err != nil{
		return nil, err
	}

	return &recommendation.GetRecommendationForUserResponse{
		Movies: recommendedMovies.GetMovies(),
	}, nil
}

func NewRecommendationService(conf *config.Config, uClient users.UserServiceClient, mClient movies.MoviesServiceClient) RecommendationServiceImplementation{
	return RecommendationServiceImplementation{
		Conf: conf,
		uClient: uClient,
		mClient: mClient,
	}
}
