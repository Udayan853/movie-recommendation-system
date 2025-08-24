package database

import (
	"gorm.io/gorm"
	"gorm.io/driver/postgres"
	"github.com/Udayan853/movie-recommendation-system/services/movies/internal/config"
)

type DBX struct{
	Queries *gorm.DB
}

func New(conf *config.Config) *DBX{
	dbUri := "postgres://" + conf.POSTGRES_USER + ":" + conf.POSTGRES_PASSWORD + "@" + conf.POSTGRES_HOST + ":" + conf.POSTGRES_PORT + "/" + conf.POSTGRES_DB + "?sslmode=disable" 
	db, err := gorm.Open(postgres.Open(dbUri), &gorm.Config{})
	if err != nil{
		panic(err)
	}	
	if err = db.AutoMigrate(&Movie{}); err != nil{
		panic(err)
	}

	return &DBX{
		Queries: db,
	}
}
