package main

import (
	"net"
	"google.golang.org/grpc"
	"github.com/Udayan853/movie-recommendation-system/pkg/pb/movies"
	"github.com/Udayan853/movie-recommendation-system/services/movies/internal/app"
)

func main(){
	srv := app.NewServiceImplementations()
	applicationServer := grpc.NewServer()

	movies.RegisterMoviesServiceServer(applicationServer, &srv.MovieServiceImplementation)

	srv.Conf.Logger.Info("Starting movies grpc server", "HOST", srv.Conf.MOVIES_BIND_ADDR, "PORT", srv.Conf.MOVIES_PORT)
	lis, err := net.Listen("tcp", srv.Conf.MOVIES_BIND_ADDR + ":" + srv.Conf.MOVIES_PORT)
	if err != nil{
		panic(err)
	}

	applicationServer.Serve(lis)
}
