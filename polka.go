package main

import (
	"encoding/json"
	"os"
	// "log"
	"net/http"

	"github.com/google/uuid"
	"github.com/shidou26/chirpy/internal/auth"
)

func (apiCfg *apiConfig) handlerUpgrade(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Event string `json:"event"`
		Data  struct {
			UserID string `json:"user_id"`
		} `json:"data"`
	}

	apiKey, err := auth.GetAPIKey(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "couldn't authorize", err)
		return
	}

	if apiKey != os.Getenv("POLKA_KEY") {
		respondWithError(w, http.StatusUnauthorized, "couldn't authorize", err)
		return
	}

	// log.Println("Decoding parameters")
	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	if err := decoder.Decode(&params); err != nil {
		respondWithError(w, http.StatusNoContent, "Couldn't decode", err)
		return
	}

	// log.Println("Checking event type")
	if params.Event != "user.upgraded" {
		respondWithError(w, http.StatusNoContent, "Not upgraded", nil)
		return
	}

	if len(params.Data.UserID) == 0 {
		respondWithError(w, http.StatusNotFound, "User ID not found", nil)
		return
	}

	userID, err := uuid.Parse(params.Data.UserID)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Couldn't parse", err)
		return
	}

	// log.Println(userID)
	err = apiCfg.dbQueries.UpgradeUser(r.Context(), userID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't upgrade", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
