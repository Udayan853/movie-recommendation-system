package main

import (
	"net"
	"google.golang.org/grpc"
	"github.com/Udayan853/movie-recommendation-system/pkg/pb/users"
	"github.com/Udayan853/movie-recommendation-system/services/users/internal/app"
)

func main(){
	srv := app.NewServiceImplementations()
	applicationServer := grpc.NewServer()

	users.RegisterUserServiceServer(applicationServer, &srv.UserServiceImplementation)

	srv.Conf.Logger.Info("Starting movies grpc server", "HOST", srv.Conf.USERS_BIND_ADDR, "PORT", srv.Conf.USERS_PORT)
	lis, err := net.Listen("tcp", srv.Conf.USERS_BIND_ADDR + ":" + srv.Conf.USERS_PORT)
	if err != nil{
		panic(err)
	}

	applicationServer.Serve(lis)
}
