package app

import (
	"github.com/joho/godotenv"
	"github.com/Udayan853/movie-recommendation-system/services/movies/internal/config"
	"github.com/Udayan853/movie-recommendation-system/services/movies/internal/database"
	"github.com/Udayan853/movie-recommendation-system/services/movies/internal/handlers"
)

type ServiceImplementations struct{
	handlers.MovieServiceImplementation
}

func NewServiceImplementations() *ServiceImplementations{
	err := godotenv.Load()
	if err != nil{
		panic(err)
	}

	conf := config.Load()
	db := database.New(conf.POSTGRES_URL)

	services := ServiceImplementations{
		MovieServiceImplementation: handlers.NewMovieService(conf, db),
	}

	return &services
}
