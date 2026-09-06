package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/Rai-shwith/rss-aggregator/internal/database"
	"github.com/google/uuid"
)

func (apiCfg *apiConfig) handlerCreateFeedFollow(w http.ResponseWriter, r *http.Request, user database.User) {
	type parameters struct {
		FeedId uuid.UUID `json:"feed_id"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		RespondWithError(w, 400, fmt.Sprintf("Error parsing the json: %v", err))
		return
	}

	feedFollow, err := apiCfg.DB.CreateFeedFollow(r.Context(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		FeedID:      params.FeedId,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		UserID: user.ID,
	})

	if err != nil {
		RespondWithError(w, 400, fmt.Sprintf("Couldn't Follow Feed: %v", err))
		return
	}
	RespondWithJson(w, 201, databaseFeedFollowtoFeedFollow(feedFollow))

}


func (apiCfg *apiConfig) handlerGetFeedFollows(w http.ResponseWriter,r *http.Request, user database.User) {

	feeds,err := apiCfg.DB.GetFeedFollows(r.Context(),user.ID)
	if err != nil{
		RespondWithError(w,400,fmt.Sprintf("Coundn't fetch feeds %v",err))
	}
	RespondWithJson(w,201,databaseFeedsToFeeds(feeds))
}