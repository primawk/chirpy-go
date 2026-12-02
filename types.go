package main

import (
	"time"

	"github.com/google/uuid"
)

type returnErr struct {
	Error string `json:"error"`
}

type reqEmailPass struct {
	Password string `json:"password"`
	Email    string `json:"email"`
}

type reqBodyLogin struct {
	Password string `json:"password"`
	Email    string `json:"email"`
}

type User struct {
	ID          uuid.UUID `json:"id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Email       string    `json:"email"`
	IsChirpyRed bool      `json:"is_chirpy_red"`
}

type UserWithTokens struct {
	ID           uuid.UUID `json:"id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	Email        string    `json:"email"`
	Token        string    `json:"token"`
	RefreshToken string    `json:"refresh_token"`
	IsChirpyRed  bool      `json:"is_chirpy_red"`
}

type Chirp struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	UserID    uuid.UUID `json:"user_id"`
}

type reqCreateChirp struct {
	Body string `json:"body"`
}

type refreshTokenResp struct {
	Token string `json:"token"`
}

type ReqBodyPolka struct {
	Event string `json:"event"`
	Data  struct {
		UserID string `json:"user_id"`
	} `json:"data"`
}
