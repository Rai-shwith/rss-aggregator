package main

import "net/http"

func handler_readiness(w http.ResponseWriter, r *http.Request){
	RespondWithJson(w,200, struct{}{})
}