package app

import (
	"github.com/Udayan853/movie-recommendation-system/services/recommendation/internal/config"
	"github.com/Udayan853/movie-recommendation-system/services/recommendation/internal/clients"
	"github.com/Udayan853/movie-recommendation-system/services/recommendation/internal/handlers"
)

type AllServiceImplementations struct{
	handlers.RecommendationServiceImplementation
}

func NewServiceImplementations() *AllServiceImplementations{
	conf := config.Load() 
	uClient := clients.NewUsersClient(conf)
	mClient := clients.NewMoviesClient(conf)

	srv := AllServiceImplementations{
		RecommendationServiceImplementation: handlers.NewRecommendationService(conf, uClient, mClient),
	}
	return &srv
}
