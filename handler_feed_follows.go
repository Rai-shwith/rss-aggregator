package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/Rai-shwith/rss-aggregator/internal/database"
	"github.com/go-chi/chi"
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
		return
	}
	RespondWithJson(w,201,databaseFeedFollowstoFeedFollows(feeds))
}


func (apiCfg *apiConfig) handlerDeleteFeedFollows(w http.ResponseWriter,r *http.Request, user database.User) {
	feedFollowIdStr := chi.URLParam(r,"feedFollowId")
	feedFollowId,err := uuid.Parse(feedFollowIdStr)
	if err != nil{
		RespondWithError(w,400,fmt.Sprintf("Invalid user feed id: %v",err))
		return
	}
	
	err = apiCfg.DB.DeleteFeedFollow(r.Context(),database.DeleteFeedFollowParams{
		UserID: user.ID,
		ID: feedFollowId,
	})

	if err != nil{
		RespondWithError(w,400,fmt.Sprintf("Couldn't delete the feed: %v",err))
		return
	}
	RespondWithJson(w, 204, struct {}{})
}
