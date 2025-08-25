package handlers

import (
	"errors"
	"context"
	"gorm.io/gorm"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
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
		return nil, status.Error(codes.InvalidArgument, codes.InvalidArgument.String())
	}
	result, err := m.DB.GetMovieById(ctx, uint(r.GetId()))
	if err != nil{
		return nil, status.Error(codes.NotFound, codes.NotFound.String())
	}

	response := movies.GetMovieByIdResponse{
		Movie: &movies.Movie{
			Id: int32(result.ID),
			Name: result.Name,
			Genre: result.Genre,
		},
	}

	return &response, nil
}

func (m *MovieServiceImplementation) GetAllMovies(ctx context.Context, _ *movies.GetAllMoviesRequest) (*movies.GetAllMoviesResponse, error){
	result, err := m.DB.GetAllMovies(ctx)
	if err != nil{
		return nil, status.Errorf(codes.Internal, "%v", err)
	}

	allMovies := make([]*movies.Movie, len(result))
	
	for idx, curMovie := range result{
		allMovies[idx] = &movies.Movie{
			Id: int32(curMovie.ID),
			Name: curMovie.Name,
			Genre: curMovie.Genre,
		}
	}

	response := movies.GetAllMoviesResponse{
		Movies: allMovies,
	}

	return &response, nil
}

func (m *MovieServiceImplementation) CreateMovie(ctx context.Context, r *movies.CreateMovieRequest) (*movies.CreateMovieResponse, error){
	if r.GetName() == "" || r.GetGenre() == ""{
		return nil, status.Error(codes.InvalidArgument, codes.InvalidArgument.String())
	}

	createPayload := database.Movie{
		Name: r.GetName(),
		Genre: r.GetGenre(),
	}

	err := m.DB.CreateMovie(ctx, &createPayload)
	if err != nil{
		if errors.Is(err, gorm.ErrDuplicatedKey){
			return nil, status.Error(codes.AlreadyExists, codes.AlreadyExists.String())
		} else{
			return nil, status.Errorf(codes.Internal, "%v", err)
		}
	}

	response := movies.CreateMovieResponse{
		Movie: &movies.Movie{
			Id: int32(createPayload.ID),
			Name: createPayload.Name,
			Genre: createPayload.Genre,
		},
	}

	return &response, nil
}

func (m *MovieServiceImplementation) GetAllMoviesByIds(ctx context.Context, r *movies.GetAllMoviesByIdsRequest) (*movies.GetAllMoviesByIdsResponse, error){
	result, err := m.DB.GetAllMoviesByIds(ctx, r.GetIds())
	if err != nil{
		return nil, status.Error(codes.NotFound, codes.NotFound.String())
	}

	allMovies := make([]*movies.Movie, len(result))
	
	for idx, curMovie := range result{
		allMovies[idx] = &movies.Movie{
			Id: int32(curMovie.ID),
			Name: curMovie.Name,
			Genre: curMovie.Genre,
		}
	}

	response := movies.GetAllMoviesByIdsResponse{
		Movies: allMovies,
	}

	return &response, nil
}

func NewMovieService(conf *config.Config, db *database.DBX) MovieServiceImplementation{
	return MovieServiceImplementation{
		Conf: conf,
		DB: db,
	}
}
