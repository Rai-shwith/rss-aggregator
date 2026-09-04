package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/Rai-shwith/rss-aggregator/internal/auth"
	"github.com/Rai-shwith/rss-aggregator/internal/database"
	"github.com/google/uuid"
)

func (apiCfg *apiConfig) handlerCreateUser(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Name string `json:"name"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		RespondWithError(w, 400, fmt.Sprintf("Error parsing the json: %v", err))
		return
	}

	user, err := apiCfg.DB.CreateUser(r.Context(), database.CreateUserParams{
		ID:        uuid.New(),
		Name:      params.Name,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	})

	if err != nil {
		RespondWithError(w, 400, fmt.Sprintf("Couldn't create User: %v", err))
		return
	}
	RespondWithJson(w, 201, databaseUserToUser(user))

}

func (apiCfg *apiConfig) handlerGetUser(w http.ResponseWriter, r *http.Request) {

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
	RespondWithJson(w, 200, databaseUserToUser(user))
}
