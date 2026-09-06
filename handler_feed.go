package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/Rai-shwith/rss-aggregator/internal/database"
	"github.com/google/uuid"
)

func (apiCfg *apiConfig) handlerCreateFeed(w http.ResponseWriter, r *http.Request, user database.User) {
	type parameters struct {
		Name string `json:"name"`
		URL string `json:"url"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		RespondWithError(w, 400, fmt.Sprintf("Error parsing the json: %v", err))
		return
	}

	feed, err := apiCfg.DB.CreateFeed(r.Context(), database.CreateFeedParams{
		ID:        uuid.New(),
		Name:      params.Name,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		Url: params.URL,
		UserID: user.ID,
	})

	if err != nil {
		RespondWithError(w, 400, fmt.Sprintf("Couldn't create Feed: %v", err))
		return
	}
	RespondWithJson(w, 201, databaseFeedToFeed(feed))

}


func (apiCfg *apiConfig) HandlerGetFeeds(w http.ResponseWriter, r *http.Request){
	feeds,err := apiCfg.DB.GetAllFeed(r.Context())
	if err != nil {
		RespondWithError(w,400,fmt.Sprintf("Couldn't Get Feeds %v",err))
	}
	RespondWithJson(w,201,databaseFeedsToFeeds(feeds))	
}