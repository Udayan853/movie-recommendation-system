package routes

import (
	"strconv"
	"net/http"
	"encoding/json"
	"github.com/Udayan853/movie-recommendation-system/pkg/pb/movies"
	"github.com/Udayan853/movie-recommendation-system/internal/utils"
	"github.com/Udayan853/movie-recommendation-system/internal/config"
	"github.com/Udayan853/movie-recommendation-system/internal/middleware"
)

type MoviesHandler struct{
	Conf *config.Config
	mClient movies.MoviesServiceClient
}

func (m *MoviesHandler) getMovies(w http.ResponseWriter, r *http.Request){
	recordCountValues := r.URL.Query()["records"]
	recordCount := 10

	if len(recordCountValues) > 0{
		recordCount, _ := strconv.Atoi(recordCountValues[0])
		if recordCount < 0{
			utils.RespondWithErr(w, http.StatusNotFound, http.StatusText(http.StatusNotFound))
			return
		}
	}

	res, err := m.mClient.GetAllMovies(r.Context(), &movies.GetAllMoviesRequest{
		RecordCount: int32(recordCount),
	})

	if err != nil{
		utils.RespondWithErr(w, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError))
		return
	}

	utils.RespondWithJSON(w, http.StatusOK, res.Movies)
}

func (m *MoviesHandler) getMovieById(w http.ResponseWriter, r *http.Request){
	movieId, err := strconv.Atoi(r.PathValue("movieId"))
	if err != nil || movieId <= 0{
		utils.RespondWithErr(w, http.StatusNotFound, http.StatusText(http.StatusNotFound))
		return
	}
	res, err := m.mClient.GetMovieById(r.Context(), &movies.GetMovieByIdRequest{
		Id: int32(movieId),
	})
	
	if err != nil{
		utils.RespondWithErr(w, http.StatusNotFound, http.StatusText(http.StatusNotFound))
		return
	}

	utils.RespondWithJSON(w, http.StatusOK, res.Movie)
}

func (m *MoviesHandler) createMovie(w http.ResponseWriter, r *http.Request){
	createMovieRequest := movies.CreateMovieRequest{}

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	err := decoder.Decode(&createMovieRequest)
	if err != nil || createMovieRequest.Genre == "" || createMovieRequest.Name == ""{
		utils.RespondWithErr(w, http.StatusBadRequest, http.StatusText(http.StatusBadRequest))
		return
	}

	res, err := m.mClient.CreateMovie(r.Context(), &createMovieRequest)
	if err != nil{
		utils.RespondWithErr(w, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError))
		return
	}

	utils.RespondWithJSON(w, http.StatusOK, res.Movie)
}

func RegisterMoviesRoute(mux *http.ServeMux, conf *config.Config, mClient movies.MoviesServiceClient){
	moviesHandler := MoviesHandler{
		Conf: conf,
		mClient: mClient,
	}

	mux.Handle("GET /api/movies", middleware.AuthenticateUser(http.HandlerFunc(moviesHandler.getMovies), conf))
	mux.Handle("GET /api/movies/{movieId}", middleware.AuthenticateUser(http.HandlerFunc(moviesHandler.getMovieById), conf))
	mux.Handle("POST /api/movies",middleware.AuthenticateUser(http.HandlerFunc(moviesHandler.createMovie), conf))
}
