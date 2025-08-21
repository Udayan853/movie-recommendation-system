package clients

import (
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"github.com/Udayan853/movie-recommendation-system/pkg/pb/movies"
	"github.com/Udayan853/movie-recommendation-system/services/recommendation/internal/config"
)

func NewMoviesClient(conf *config.Config) movies.MoviesServiceClient{
	addr := conf.MOVIES_HOST + ":" + conf.MOVIES_PORT
	client, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil{
		panic(err)
	}

	return movies.NewMoviesServiceClient(client)
}
