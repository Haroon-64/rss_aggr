package main

import (
	"fmt"
	"net/http"

	"github.com/Haroon-64/rss_aggr/auth"
	"github.com/Haroon-64/rss_aggr/internal/database"
)

type authedHandler func(http.ResponseWriter, *http.Request, database.User)

func (cfg *apiConfig) middlewareAuth(handler authedHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		apikey, err := auth.GetApiKey(r.Header)
		if err != nil {
			respondWithError(w, 403, fmt.Sprintf("auth error: %v", err))
			return
		}
		user, err := cfg.DB.GetuserByApiKey(r.Context(), apikey)
		if err != nil {
			respondWithError(w, 400, fmt.Sprintf("faield to get user: %v", err))
			return
		}

		handler(w, r, user)
	}
}
