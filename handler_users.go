package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/primawk/chirpy-go/internal/auth"
	"github.com/primawk/chirpy-go/internal/database"
)

func (cfg *apiConfig) handlerCreateUser(w http.ResponseWriter, req *http.Request) {
	decoder := json.NewDecoder(req.Body)
	params := reqEmailPass{}
	err := decoder.Decode(&params)

	if err != nil {
		content := fmt.Sprintf("Error decoding parameters: %s", err)
		respondWithError(w, http.StatusInternalServerError, content)
		return
	}

	hashedPass, err := auth.HashPassword(params.Password)

	if err != nil {
		content := fmt.Sprintf("Error hashing the password: %s", err)
		respondWithError(w, http.StatusInternalServerError, content)
	}

	payload := database.CreateUserParams{
		ID:             uuid.New(),
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
		Email:          params.Email,
		HashedPassword: hashedPass,
	}

	user, err := cfg.db.CreateUser(req.Context(), payload)

	if err != nil {
		content := fmt.Sprintf("Error creating user: %s", err)
		respondWithError(w, http.StatusBadRequest, content)
		return
	}

	respBody := User{
		ID:        user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email:     user.Email,
	}

	respondWithJSON(w, http.StatusCreated, respBody)
}

func (cfg *apiConfig) handlerResetUsers(w http.ResponseWriter, req *http.Request) {
	if cfg.platform != "dev" {
		respondWithError(w, http.StatusForbidden, "forbidden endpoint")
		return
	}

	if err := cfg.db.DeleteUsers(req.Context()); err != nil {
		content := fmt.Sprintf("error resetting users: %s\n", err)
		respondWithError(w, http.StatusBadRequest, content)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (cfg *apiConfig) handlerLogin(w http.ResponseWriter, req *http.Request) {
	decoder := json.NewDecoder(req.Body)
	params := reqBodyLogin{}
	err := decoder.Decode(&params)

	if err != nil {
		content := fmt.Sprintf("Error decoding parameters: %s", err)
		respondWithError(w, http.StatusInternalServerError, content)
		return
	}

	user, err := cfg.db.GetUser(req.Context(), params.Email)

	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Incorrect email or password")
		return
	}

	match, err := auth.CheckPasswordHash(params.Password, user.HashedPassword)

	if err != nil {
		content := fmt.Sprintf("Error matching hashed password: %s", err)
		respondWithError(w, http.StatusInternalServerError, content)
		return
	}

	if !match {
		respondWithError(w, http.StatusUnauthorized, "Incorrect email or password")
		return
	}

	tokenJWT, err := auth.MakeJWT(user.ID, cfg.secret, time.Duration(3600)*time.Second)

	if err != nil {
		content := fmt.Sprintf("Error making the jwt token : %s", err)
		respondWithError(w, http.StatusBadRequest, content)
		return
	}

	payload := database.CreateRefreshTokenParams{
		Token:     auth.MakeRefreshToken(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		ExpiresAt: time.Now().UTC().Add(60 * 24 * time.Hour),
		RevokedAt: sql.NullTime{},
	}

	refreshToken, err := cfg.db.CreateRefreshToken(req.Context(), payload)

	if err != nil {
		content := fmt.Sprintf("Error adding refresh token to db: %s", err)
		respondWithError(w, http.StatusBadRequest, content)
		return
	}

	respBody := UserWithTokens{
		ID:           user.ID,
		CreatedAt:    user.CreatedAt,
		UpdatedAt:    user.UpdatedAt,
		Email:        user.Email,
		Token:        tokenJWT,
		RefreshToken: refreshToken.Token,
		IsChirpyRed:  user.IsChirpyRed,
	}

	respondWithJSON(w, http.StatusOK, respBody)
}

func (cfg *apiConfig) handlerPutUser(w http.ResponseWriter, req *http.Request) {
	decoder := json.NewDecoder(req.Body)
	params := reqBodyLogin{}
	err := decoder.Decode(&params)

	if err != nil {
		content := fmt.Sprintf("Error decoding parameters: %s", err)
		respondWithError(w, http.StatusInternalServerError, content)
		return
	}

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

	hashedPass, err := auth.HashPassword(params.Password)

	if err != nil {
		content := fmt.Sprintf("Error hashing the password: %s", err)
		respondWithError(w, http.StatusInternalServerError, content)
	}

	payload := database.PutUserDetailParams{
		ID:             userId,
		Email:          params.Email,
		HashedPassword: hashedPass,
	}

	user, err := cfg.db.PutUserDetail(req.Context(), payload)

	if err != nil {
		content := fmt.Sprintf("error put user's detail: %s", err)
		respondWithError(w, http.StatusBadRequest, content)
		return
	}

	respBody := User{
		ID:          user.ID,
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
		Email:       user.Email,
		IsChirpyRed: user.IsChirpyRed,
	}

	respondWithJSON(w, http.StatusOK, respBody)
}
