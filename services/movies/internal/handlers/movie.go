package handlers

import (
	"errors"
	"context"
	"google.golang.org/protobuf/types/known/timestamppb"
	"github.com/Udayan853/movie-recommendation-system/pkg/pb/movies"
	"github.com/Udayan853/movie-recommendation-system/services/movies/internal/config"
	"github.com/Udayan853/movie-recommendation-system/services/movies/internal/database"
)

var (
	InvalidIdErr error = errors.New("Invalid ID") 
)

type MovieServiceImplementation struct{
	Conf *config.Config
	DB *database.DBX
	movies.UnimplementedMoviesServiceServer
}

func (m *MovieServiceImplementation) GetMovieById(ctx context.Context, r *movies.GetMovieByIdRequest) (*movies.GetMovieByIdResponse, error){
	if r.GetId() < 0{
		return nil, InvalidIdErr
	}
	result, err := m.DB.GetMovieById(ctx, uint(r.GetId()))
	if err != nil{
		return nil, err
	}

	response := movies.GetMovieByIdResponse{
		Movie: &movies.Movie{
			Id: int32(result.ID),
			Name: result.Name,
			Genre: result.Genre,
			CreatedAt: timestamppb.New(result.CreatedAt),
			UpdatedAt:timestamppb.New(result.UpdatedAt),
		},
	}

	return &response, nil
}

func (m *MovieServiceImplementation) GetAllMovies(ctx context.Context, _ *movies.GetAllMoviesRequest) (*movies.GetAllMoviesResponse, error){
	result, err := m.DB.GetAllMovies(ctx)
	if err != nil{
		return nil, err
	}

	allMovies := make([]*movies.Movie, len(result))
	
	for idx, curMovie := range result{
		allMovies[idx] = &movies.Movie{
			Id: int32(curMovie.ID),
			Name: curMovie.Name,
			Genre: curMovie.Genre,
			CreatedAt: timestamppb.New(curMovie.CreatedAt),
			UpdatedAt: timestamppb.New(curMovie.UpdatedAt),
		}
	}

	response := movies.GetAllMoviesResponse{
		Movies: allMovies,
	}

	return &response, nil
}

func (m *MovieServiceImplementation) CreateMovie(ctx context.Context, r *movies.CreateMovieRequest) (*movies.CreateMovieResponse, error){
	createPayload := database.Movie{
		Name: r.GetName(),
		Genre: r.GetGenre(),
	}

	err := m.DB.CreateMovie(ctx, &createPayload)
	if err != nil{
		return nil, err
	}

	response := movies.CreateMovieResponse{
		Movie: &movies.Movie{
			Id: int32(createPayload.ID),
			Name: createPayload.Name,
			Genre: createPayload.Genre,
			CreatedAt: timestamppb.New(createPayload.CreatedAt),
			UpdatedAt: timestamppb.New(createPayload.UpdatedAt),
		},
	}

	return &response, nil
}

func NewMovieService(conf *config.Config, db *database.DBX) MovieServiceImplementation{
	return MovieServiceImplementation{
		Conf: conf,
		DB: db,
	}
}

