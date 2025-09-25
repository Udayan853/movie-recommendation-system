package routes

import (
	"net/http"
	"encoding/json"
	"github.com/Udayan853/movie-recommendation-system/pkg/pb/users"
	"github.com/Udayan853/movie-recommendation-system/internal/utils"
	"github.com/Udayan853/movie-recommendation-system/internal/config"
)

type AuthHandler struct{
	Conf *config.Config
	uClient users.UserServiceClient
}

type LoginRequest struct{
	Email string `json:"email"`
	Password string `json:"password"`
}

type TokenResponse struct{
	Token string `json:"token"`
}

func (a *AuthHandler) userLogin(w http.ResponseWriter, r *http.Request){
	req := LoginRequest{}

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	err := decoder.Decode(&req)

	if err != nil || len(req.Email) == 0 || len(req.Password) == 0{
		a.Conf.Logger.Debug("Error on login", "Error", err, "Email", req.Email, "Password", req.Password)
		utils.RespondWithErr(w, http.StatusBadRequest, http.StatusText(http.StatusBadRequest))
		return
	}

	LoginResponse, err := a.uClient.Login(r.Context(), &users.LoginRequest{
		Email: req.Email,
		Password: req.Password,
	})

	if err != nil || LoginResponse.Token == ""{
		a.Conf.Logger.Debug("Error on login", "Error", err, "Token", LoginResponse.Token)
		utils.RespondWithErr(w, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError))
		return
	}

	utils.RespondWithJSON(w, http.StatusOK, TokenResponse{
		Token: LoginResponse.Token,
	})
}

func RegisterAuthRoute(mux *http.ServeMux, conf *config.Config, uClient users.UserServiceClient){
	handler := AuthHandler{
		Conf: conf,
		uClient: uClient,
	}

	mux.HandleFunc("/api/login", handler.userLogin)
}
