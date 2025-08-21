package clients

import (
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"github.com/Udayan853/movie-recommendation-system/pkg/pb/users"
	"github.com/Udayan853/movie-recommendation-system/services/recommendation/internal/config"
)

func NewUsersClient(conf *config.Config) users.UserServiceClient{
	addr := conf.USERS_HOST + ":" + conf.USERS_PORT
	client, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil{
		panic(err)
	}

	return users.NewUserServiceClient(client)
}
