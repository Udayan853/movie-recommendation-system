package server

import (
	"net/http"
	"github.com/Udayan853/movie-recommendation-system/pkg/pb/users"
	"github.com/Udayan853/movie-recommendation-system/pkg/pb/movies"
	"github.com/Udayan853/movie-recommendation-system/internal/config"
	"github.com/Udayan853/movie-recommendation-system/internal/routes"
	"github.com/Udayan853/movie-recommendation-system/internal/clients"
	"github.com/Udayan853/movie-recommendation-system/pkg/pb/recommendation"
)

type Server struct{
	Mux *http.ServeMux
	Conf *config.Config
	mClient movies.MoviesServiceClient
	uClient users.UserServiceClient
	rClient recommendation.RecommendationServiceClient
}

func NewServer() *Server{
	conf := config.Load()
	srv := &Server{
		Mux: http.NewServeMux(),
		Conf: conf,
		mClient: clients.NewMoviesClient(conf),
		uClient: clients.NewUsersClient(conf),
		rClient: clients.NewRecommendationClient(conf),
	}

	srv.registerRoutes()

	return srv
}

func (s *Server) registerRoutes(){	
	routes.RegisterRecommendationRoute(s.Mux, s.Conf, s.rClient)
	routes.RegisterUsersRoute(s.Mux, s.Conf, s.uClient)	
	routes.RegisterMoviesRoute(s.Mux, s.Conf, s.mClient)	
	routes.RegisterAuthRoute(s.Mux, s.Conf, s.uClient)
	routes.RegisterSystemRoute(s.Mux, s.Conf)
}
