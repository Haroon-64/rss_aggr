package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/Haroon-64/rss_aggr/internal/database"
	"github.com/go-chi/chi"
	"github.com/google/uuid"
)

func (apiCfg *apiConfig) handlerCreateFeedFollow(w http.ResponseWriter, r *http.Request, user database.User) {

	type parameters struct {
		FeedID uuid.UUID `json:"feed_id"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("error parsing json %v:", err))
		return
	}
	feedFollows, err := apiCfg.DB.CreateFeedFollow(r.Context(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		UserID:    user.ID,
		FeedID:    params.FeedID,
	})

	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("faield to create feed follow : %v", err))
		return
	}

	respondWithJSON(w, 201, DBFeedFollowToFeedFollow(feedFollows))
}

func (apiCfg *apiConfig) handlerGetFeedFollows(w http.ResponseWriter, r *http.Request, user database.User) {
	feedFollows, err := apiCfg.DB.GetFeedFollows(r.Context(), user.ID)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("couldnt get feedfollows %v", err))
		return
	}

	respondWithJSON(w, 200, DBFeedFollowsToFeedFollows(feedFollows))

}


func (apiCfg *apiConfig) handlerDeleteFeedFollow(w http.ResponseWriter, r *http.Request, user database.User) {
	feedFollowStr:=chi.URLParam(r,"feedFollowId")
	feedFollowId,err := uuid.Parse(feedFollowStr)
	if err!=nil{
		respondWithError(w,400,fmt.Sprintf("couldnt parse follow id %v",err))
		return
	}

	err =apiCfg.DB.DeleteFeedFollows(r.Context(),database.DeleteFeedFollowsParams{
		ID: feedFollowId,
		UserID: user.ID,
	})
	if err!=nil{
		respondWithError(w,400, fmt.Sprintf("couldnt delte follow %v",err))
		return
	}
	respondWithJSON(w,200,struct{}{})

}