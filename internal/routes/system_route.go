package routes

import (
	"net/http"
	"github.com/Udayan853/movie-recommendation-system/internal/utils"
	"github.com/Udayan853/movie-recommendation-system/internal/config"
)

type SystemHandler struct{
	Conf *config.Config
}

func (s *SystemHandler) healthCheck(w http.ResponseWriter, r *http.Request){
	utils.RespondWithJSON(w, http.StatusOK, http.StatusText(http.StatusOK))
}

func RegisterSystemRoute(mux *http.ServeMux, conf *config.Config){
	systemHandler := SystemHandler{
		Conf: conf,
	}

	mux.HandleFunc("GET /healthz", systemHandler.healthCheck)
}
