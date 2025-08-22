package clients

import (
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"github.com/Udayan853/movie-recommendation-system/pkg/pb/recommendation"
	"github.com/Udayan853/movie-recommendation-system/internal/config"
)

func NewRecommendationClient(conf *config.Config) recommendation.RecommendationServiceClient{
	addr := conf.RECOMMENDATION_HOST + ":" + conf.RECOMMENDATION_PORT
	client, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil{
		panic(err)
	}

	return recommendation.NewRecommendationServiceClient(client)
}
