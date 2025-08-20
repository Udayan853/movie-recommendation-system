package app

import (
	"github.com/joho/godotenv"
	"github.com/Udayan853/movie-recommendation-system/services/users/internal/handlers"
	"github.com/Udayan853/movie-recommendation-system/services/users/internal/config"
	"github.com/Udayan853/movie-recommendation-system/services/users/internal/database"
)

type ServiceImplementations struct{
	handlers.UserServiceImplementation
}

func NewServiceImplementations() *ServiceImplementations{
	err := godotenv.Load()
	if err != nil{
		panic(err)
	}

	conf := config.Load()
	db := database.New(conf)

	srv := ServiceImplementations{
		UserServiceImplementation: handlers.NewUserService(db, conf),
	}

	return &srv
}
