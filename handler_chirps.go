package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/primawk/chirpy-go/internal/auth"
	"github.com/primawk/chirpy-go/internal/database"
)

func (cfg *apiConfig) handlerCreateChirp(w http.ResponseWriter, req *http.Request) {
	decoder := json.NewDecoder(req.Body)
	params := reqCreateChirp{}
	err := decoder.Decode(&params)

	if err != nil {
		content := fmt.Sprintf("Error decoding parameters: %s", err)
		respondWithError(w, http.StatusInternalServerError, content)
		return
	}

	bearerToken, err := auth.GetBearerToken((req.Header))

	if err != nil {
		content := fmt.Sprintf("Error getting the bearer token: %s", err)
		respondWithError(w, http.StatusUnauthorized, content)
		return
	}

	userId, err := auth.ValidateJWT(bearerToken, cfg.secret)

	if err != nil {
		content := fmt.Sprintf("Error validating the jwt token: %s", err)
		respondWithError(w, http.StatusUnauthorized, content)
		return
	}

	if len(params.Body) > 140 {
		respondWithError(w, http.StatusBadRequest, "Chirp is too long")
		return
	}

	payload := database.CreateChirpParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Body:      cleanChirpBody(params.Body),
		UserID:    userId,
	}

	chirp, err := cfg.db.CreateChirp(req.Context(), payload)

	if err != nil {
		content := fmt.Sprintf("Error creating chirp: %s", err)
		respondWithError(w, http.StatusBadRequest, content)
		return
	}

	chirpCreated := Chirp{
		ID:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body:      chirp.Body,
		UserID:    chirp.UserID,
	}

	respondWithJSON(w, http.StatusCreated, chirpCreated)
}

func (cfg *apiConfig) handlerFetchChirps(w http.ResponseWriter, req *http.Request) {
	filter := req.URL.Query().Get("author_id")
	sortQuery := req.URL.Query().Get("sort")

	userId, err := uuid.Parse(filter)

	if err != nil && len(filter) > 0 {
		content := fmt.Sprintf("Error parsing the user id: %s", err)
		respondWithError(w, http.StatusBadRequest, content)
		return
	}

	var chirps []database.Chirp

	if userId != uuid.Nil {
		chirps, err = cfg.db.GetChirpsWithQueries(req.Context(), userId)
	} else {
		chirps, err = cfg.db.GetChirps(req.Context())
	}

	if err != nil {
		content := fmt.Sprintf("Error fetching chirps: %s", err)
		respondWithError(w, http.StatusBadRequest, content)
		return
	}

	var result []Chirp

	for _, chirp := range chirps {
		chirpJson := Chirp{
			ID:        chirp.ID,
			CreatedAt: chirp.CreatedAt,
			UpdatedAt: chirp.UpdatedAt,
			Body:      chirp.Body,
			UserID:    chirp.UserID,
		}
		result = append(result, chirpJson)
	}

	sort.Slice(result, func(i, j int) bool {
		if sortQuery == "desc" {
			return result[i].CreatedAt.After(result[j].CreatedAt)
		}
		return result[i].CreatedAt.Before(result[j].CreatedAt)
	})

	respondWithJSON(w, http.StatusOK, result)
}

func (cfg *apiConfig) handlerFetchChirp(w http.ResponseWriter, req *http.Request) {
	chirpId, err := uuid.Parse(req.PathValue("chirpID"))

	if err != nil {
		content := fmt.Sprintf("Error getting the chirp id: %s", err)
		respondWithError(w, http.StatusBadRequest, content)
		return
	}

	chirp, err := cfg.db.GetChirp(req.Context(), chirpId)

	if err != nil {
		content := fmt.Sprintf("Error fetching chirp: %s", err)
		respondWithError(w, http.StatusNotFound, content)
		return
	}

	result := Chirp{
		ID:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body:      chirp.Body,
		UserID:    chirp.UserID,
	}

	respondWithJSON(w, http.StatusOK, result)
}

func (cfg *apiConfig) handlerDeleteChirp(w http.ResponseWriter, req *http.Request) {
	accessToken, err := auth.GetBearerToken((req.Header))

	if err != nil {
		content := fmt.Sprintf("Error getting the bearer token: %s", err)
		respondWithError(w, http.StatusUnauthorized, content)
		return
	}

	userId, err := auth.ValidateJWT(accessToken, cfg.secret)

	if err != nil {
		content := fmt.Sprintf("Error validating the jwt token: %s", err)
		respondWithError(w, http.StatusUnauthorized, content)
		return
	}

	chirpId, err := uuid.Parse(req.PathValue("chirpID"))

	chirp, err := cfg.db.GetChirp(req.Context(), chirpId)

	if err != nil {
		content := fmt.Sprintf("could get chirp: %s\n", err)
		respondWithError(w, http.StatusNotFound, content)
		return
	}
	if chirp.UserID != userId {
		content := fmt.Sprintf("you can't delete this chirp: %s\n", err)
		respondWithError(w, http.StatusForbidden, content)
		return
	}

	if err := cfg.db.DeleteChirp(req.Context(), chirpId); err != nil {
		content := fmt.Sprintf("error delete chirp: %s\n", err)
		respondWithError(w, http.StatusNotFound, content)
		return
	}

	w.WriteHeader(204)
}
