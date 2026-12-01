package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"time"

	"github.com/primawk/chirpy-go/internal/auth"
	"github.com/primawk/chirpy-go/internal/database"
)

func (cfg *apiConfig) handlerRefreshToken(w http.ResponseWriter, req *http.Request) {
	refreshToken, err := auth.GetBearerToken(req.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Missing or invalid refresh token")
		return
	}

	dbToken, err := cfg.db.GetUserFromRefreshToken(req.Context(), refreshToken)

	if err != nil {
		content := fmt.Sprintf("Error getting refresh token from db: %s", err)
		respondWithError(w, http.StatusUnauthorized, content)
		return
	}

	now := time.Now().UTC()
	if dbToken.RevokedAt.Valid {
		respondWithError(w, http.StatusUnauthorized, "Refresh token is revoked")
		return
	}
	if now.After(dbToken.ExpiresAt) {
		respondWithError(w, http.StatusUnauthorized, "Refresh token is expired")
		return
	}

	tokenJWT, err := auth.MakeJWT(dbToken.UserID, cfg.secret, time.Duration(3600)*time.Second)

	if err != nil {
		content := fmt.Sprintf("Error making the jwt token : %s", err)
		respondWithError(w, http.StatusBadRequest, content)
		return
	}

	respBody := refreshTokenResp{
		Token: tokenJWT,
	}

	respondWithJSON(w, http.StatusOK, respBody)
}

func (cfg *apiConfig) handlerTokenRevoke(w http.ResponseWriter, req *http.Request) {
	refreshToken, err := auth.GetBearerToken(req.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Missing or invalid refresh token")
		return
	}

	dbToken, err := cfg.db.GetUserFromRefreshToken(req.Context(), refreshToken)
	if err != nil {
		content := fmt.Sprintf("Error getting refresh token from db: %s", err)
		respondWithError(w, http.StatusUnauthorized, content)
		return
	}

	payload := database.PostRevokeTokenParams{
		RevokedAt: sql.NullTime{
			Time:  time.Now().UTC(),
			Valid: true,
		},
		Token: dbToken.Token,
	}

	if err := cfg.db.PostRevokeToken(req.Context(), payload); err != nil {
		content := fmt.Sprintf("Error revoking a refresh token: %s", err)
		respondWithError(w, http.StatusBadRequest, content)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
