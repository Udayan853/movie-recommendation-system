package app

import (
	"github.com/Udayan853/movie-recommendation-system/services/movies/internal/config"
	"github.com/Udayan853/movie-recommendation-system/services/movies/internal/database"
	"github.com/Udayan853/movie-recommendation-system/services/movies/internal/handlers"
)

type ServiceImplementations struct{
	handlers.MovieServiceImplementation
}

func NewServiceImplementations() *ServiceImplementations{
	conf := config.Load()
	db := database.New(conf)

	services := ServiceImplementations{
		MovieServiceImplementation: handlers.NewMovieService(conf, db),
	}

	return &services
}
