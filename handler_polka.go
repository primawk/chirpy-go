package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/primawk/chirpy-go/internal/auth"
	"github.com/primawk/chirpy-go/internal/database"
)

func (cfg *apiConfig) handlerPostPolka(w http.ResponseWriter, req *http.Request) {
	decoder := json.NewDecoder(req.Body)
	params := ReqBodyPolka{}
	err := decoder.Decode(&params)

	if err != nil {
		content := fmt.Sprintf("Error decoding parameters: %s", err)
		respondWithError(w, http.StatusBadRequest, content)
		return
	}

	apiKey, err := auth.GetAPIKey((req.Header))

	if err != nil {
		content := fmt.Sprintf("Error getting the api key: %s", err)
		respondWithError(w, http.StatusUnauthorized, content)
		return
	}

	if apiKey != cfg.polkaKey {
		respondWithError(w, http.StatusUnauthorized, "Ypu are not authorized to call this endpoint")
		return
	}

	if params.Event != "user.upgraded" {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	userId, err := uuid.Parse(params.Data.UserID)

	if err != nil {
		content := fmt.Sprintf("Error parsing userId from the request: %s", err)
		respondWithError(w, http.StatusBadRequest, content)
		return
	}

	payload := database.PutUserMembershipParams{
		ID:          userId,
		IsChirpyRed: true,
	}

	if err := cfg.db.PutUserMembership(req.Context(), payload); err != nil {
		content := fmt.Sprintf("error updating user membership: %s\n", err)
		respondWithError(w, http.StatusNotFound, content)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
