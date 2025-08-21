package database

import (
	"context"
)

func (d *DBX) CreateMovie(ctx context.Context, movie *Movie) error{
	result := d.Queries.WithContext(ctx).Create(movie)
	if result.Error != nil{
		return result.Error
	}
	return nil
}

func (d *DBX) GetMovieById(ctx context.Context, id uint) (*Movie, error){
	movie := Movie{}
	result := d.Queries.WithContext(ctx).First(&movie, id)
	if result.Error != nil{
		return nil, result.Error
	}
	return &movie, nil
}

func (d *DBX) GetAllMovies(ctx context.Context) ([]Movie, error){
	movies := []Movie{}
	result := d.Queries.WithContext(ctx).Find(&movies)
	if result.Error != nil{
		return nil, result.Error
	}
	return movies, nil
}

func (d *DBX) GetAllMoviesByIds(ctx context.Context, ids []int32)([]Movie, error){
	movies := []Movie{}
	result := d.Queries.WithContext(ctx).Where(ids).Find(&movies)
	if result.Error != nil{
		return nil, result.Error
	}
	return movies, nil
}
