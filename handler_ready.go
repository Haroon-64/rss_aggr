package main

import (
	"net/http"
)

func handlerReady(w http.ResponseWriter, r *http.Request) { // standard expected by go stdlib
	respondWithJSON(w, 200, struct{}{}) 
}

