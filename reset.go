package main

import "net/http"

func (apiCfg *apiConfig) handlerReset(w http.ResponseWriter, r *http.Request) {
	if apiCfg.platform != "dev" {
		w.WriteHeader(http.StatusForbidden)
		return
	}

	err := apiCfg.dbQueries.DeleteAllUser(r.Context())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't delete all users", err)
		return
	}

	apiCfg.fileServerHits.Store(0)
	w.WriteHeader(http.StatusOK)
}
