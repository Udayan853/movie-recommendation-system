package utils

import (
	"net/http"
	"encoding/json"
)

func respond(w http.ResponseWriter, statusCode int, payload any){
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if payload != nil{
		json.NewEncoder(w).Encode(payload)
	}
}

func RespondWithErr(w http.ResponseWriter, statusCode int, params ...any){
	respond(w, statusCode, params)
}

func RespondWithJSON(w http.ResponseWriter, statusCode int, params ...any){
	respond(w, statusCode, params)
}
