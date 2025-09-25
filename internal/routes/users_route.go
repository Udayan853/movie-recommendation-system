package routes

import (
	"net/http"
	"encoding/json"
	"github.com/Udayan853/movie-recommendation-system/pkg/pb/users"
	"github.com/Udayan853/movie-recommendation-system/internal/utils"
	"github.com/Udayan853/movie-recommendation-system/internal/config"
	"github.com/Udayan853/movie-recommendation-system/internal/middleware"
)

type UserHandler struct{
	Conf *config.Config
	uClient users.UserServiceClient
}

func (u *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request){
	userRequest := users.CreateUserRequest{}

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	err := decoder.Decode(&userRequest)
	if err != nil || userRequest.Name == "" || userRequest.Email == ""{
		utils.RespondWithErr(w, http.StatusBadRequest, http.StatusText(http.StatusBadRequest))
		return
	}

	res, err := u.uClient.CreateUser(r.Context(), &userRequest)
	if err != nil{
		utils.RespondWithErr(w, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError))
		return
	}

	utils.RespondWithJSON(w, http.StatusOK, res.User)
}

func (u *UserHandler) GetUserById(w http.ResponseWriter, r *http.Request){
	res, err := u.uClient.GetUserById(r.Context(), &users.GetUserByIdRequest{
		Id: r.PathValue("userId"),
	})

	if err != nil{
		utils.RespondWithErr(w, http.StatusNotFound, http.StatusText(http.StatusNotFound))
		return
	}

	utils.RespondWithJSON(w, http.StatusOK, res.User)
}

func RegisterUsersRoute(mux *http.ServeMux, conf *config.Config, uClient users.UserServiceClient){
	userHandler := UserHandler{
		Conf: conf,
		uClient: uClient,
	}

	mux.HandleFunc("POST /api/users", userHandler.CreateUser)
	mux.Handle("GET /api/users/{userId}", middleware.AuthenticateUser(http.HandlerFunc(userHandler.GetUserById), conf))
}
