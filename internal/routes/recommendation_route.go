package routes

import (
	"net/http"
	"encoding/json"
	"github.com/Udayan853/movie-recommendation-system/internal/utils"
	"github.com/Udayan853/movie-recommendation-system/internal/config"
	"github.com/Udayan853/movie-recommendation-system/internal/middleware"
	"github.com/Udayan853/movie-recommendation-system/pkg/pb/recommendation"
)

type RecommendationHandler struct{
	Conf *config.Config
	rClient recommendation.RecommendationServiceClient
}

func (r *RecommendationHandler) getRecommendations(w http.ResponseWriter, req *http.Request){
	recommendationRequest := recommendation.GetRecommendationForUserRequest{}

	decoder := json.NewDecoder(req.Body)
	decoder.DisallowUnknownFields()
	err := decoder.Decode(&recommendationRequest)
	if err != nil{
		utils.RespondWithErr(w, http.StatusBadRequest, http.StatusText(http.StatusBadRequest))
		return
	}

	res, err := r.rClient.GetRecommendation(req.Context(), &recommendationRequest)
	if err != nil{
		utils.RespondWithErr(w, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError))
		return
	}

	utils.RespondWithJSON(w, http.StatusOK, res.Movies)
}

func RegisterRecommendationRoute(mux *http.ServeMux, conf *config.Config, rClient recommendation.RecommendationServiceClient){
	recommendationHandler := RecommendationHandler{
		Conf: conf,
		rClient: rClient,
	}

	mux.Handle("POST /api/recommendations", middleware.AuthenticateUser(http.HandlerFunc(recommendationHandler.getRecommendations), conf))
}

