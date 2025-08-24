package main

import (
	"net"
	"google.golang.org/grpc"
	"github.com/Udayan853/movie-recommendation-system/pkg/pb/recommendation"
	"github.com/Udayan853/movie-recommendation-system/services/recommendation/internal/app"
)

func main(){
	srv := app.NewServiceImplementations()
	applicationServer := grpc.NewServer()

	recommendation.RegisterRecommendationServiceServer(applicationServer, &srv.RecommendationServiceImplementation)

	srv.Conf.Logger.Info("Starting movies grpc server", "HOST", srv.Conf.RECOMMENDATION_BIND_ADDR, "PORT", srv.Conf.RECOMMENDATION_PORT)
	lis, err := net.Listen("tcp", srv.Conf.RECOMMENDATION_BIND_ADDR + ":" + srv.Conf.RECOMMENDATION_PORT)
	if err != nil{
		panic(err)
	}

	applicationServer.Serve(lis)
}
