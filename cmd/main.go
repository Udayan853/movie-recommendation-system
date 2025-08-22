package main

import (
	"net/http"
	"github.com/joho/godotenv"
	"github.com/Udayan853/movie-recommendation-system/internal/server"
)

func main(){
	err := godotenv.Load()
	if err != nil{
		panic(err)
	}
	srv := server.NewServer()
	
	app := &http.Server{
		Addr: srv.Conf.API_GATEWAY_HOST + ":" + srv.Conf.API_GATEWAY_PORT,
		Handler: srv.Mux,
	}

	srv.Conf.Logger.Info("[*] Starting the API server", "HOST", srv.Conf.API_GATEWAY_HOST, "PORT", srv.Conf.API_GATEWAY_PORT)

	err = app.ListenAndServe()
	if err != nil{
		srv.Conf.Logger.Error("[x] Failed to Start API server", "Error", err)
		panic(err)
	}
}
