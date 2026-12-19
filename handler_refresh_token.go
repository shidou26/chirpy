package main

import (
	"net/http"
	"os"
	"time"

	"github.com/shidou26/chirpy/internal/auth"
)

func (apiCfg *apiConfig) handlerRefresh(w http.ResponseWriter, r *http.Request) {
	type returnVals struct {
		Token string `json:"token"`
	}

	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't authorize", err)
		return
	}

	refreshToken, err := apiCfg.dbQueries.GetUserByRefreshToken(r.Context(), token)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't authorize", err)
		return
	}

	accessToken, err := auth.MakeJWT(refreshToken.UserID, os.Getenv("SECRET"), time.Hour)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't authorize", err)
		return
	}

	respondWithJSON(w, http.StatusOK, returnVals{
		Token: accessToken,
	})
}

func (apiCfg *apiConfig) handlerRevoke(w http.ResponseWriter, r *http.Request) {
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't authorize", err)
		return
	}

	err = apiCfg.dbQueries.Revoke(r.Context(), token)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Couldn't revoke", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
