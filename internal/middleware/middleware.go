package middleware

import (
	"context"
	"net/http"
	"github.com/Udayan853/movie-recommendation-system/internal/auth"
	"github.com/Udayan853/movie-recommendation-system/internal/utils"
	"github.com/Udayan853/movie-recommendation-system/internal/config"
)

const userIdKey string = "userId"

func AuthenticateUser(next http.Handler, conf *config.Config) http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request){
		jwtAccessToken, err := auth.GetBearerToken(r.Header)
		if err != nil{
			utils.RespondWithErr(w, http.StatusUnauthorized, http.StatusText(http.StatusUnauthorized))
			return
		}

		uid, err := auth.ValidateJWT(jwtAccessToken, conf.JWT_SECRET)
		if err != nil{
			utils.RespondWithErr(w, http.StatusUnauthorized, http.StatusText(http.StatusUnauthorized))
			return
		}	

		ctx := context.WithValue(r.Context(), userIdKey, uid)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
