package database

import (
	"gorm.io/gorm"
	"gorm.io/driver/postgres"
)

type DBX struct{
	Queries *gorm.DB
}

func New(dbURL string) *DBX{
	db, err := gorm.Open(postgres.Open(dbURL), &gorm.Config{})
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
