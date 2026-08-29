package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func RespondWithError(w http.ResponseWriter, code int, msg string){
	if code > 499{
		log.Println("5xx Error :",msg)
	}

	type errResponse struct{
		Error string `json:"error"`
	}

	RespondWithJson(w,code,errResponse{
		Error: msg,
	})
	
}

func RespondWithJson(w http.ResponseWriter, code int, payload any) {
	dat, err := json.Marshal(payload)

	if err != nil {
		log.Printf("Failed to Marshal response: %v", err)
		w.WriteHeader(500)
		return
	}
	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(dat)
}
