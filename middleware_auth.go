package main

import (
	"fmt"
	"net/http"

	"github.com/Rai-shwith/rss-aggregator/internal/auth"
	"github.com/Rai-shwith/rss-aggregator/internal/database"
)

type authedHandler func(http.ResponseWriter, *http.Request, database.User)

func (apiCfg *apiConfig) middlewareAuth(next authedHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		apiKey, err := auth.GetAPIKey(r.Header)

		if err != nil {
			RespondWithError(w, 403, fmt.Sprintf("Auth Error: %v", err))
			return
		}
		user, err := apiCfg.DB.GetUserByAPIKey(r.Context(), apiKey)
		if err != nil {
			RespondWithError(w, 404, fmt.Sprintf("Coundn't get user: %v", err))
			return
		}
		next(w,r,user)
	}
}
