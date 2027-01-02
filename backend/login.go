package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

type loginRequest struct {
	LoginID  string `json:"login_id"`
	Password string `json:"password"`
}

type loginResponse struct {
	ID       int64  `json:"id"`
	LoginID  string `json:"login_id"`
	Nickname string `json:"nickname"`
}

func (s *server) handleLogin(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}

	req.LoginID = strings.TrimSpace(req.LoginID)

	if req.LoginID == "" || req.Password == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "login_id and password are required"})
		return
	}

	queryCtx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	var resp loginResponse
	var passwordHash string

	query := `SELECT id, login_id, nickname, password_hash FROM users WHERE login_id = $1`
	err := s.pool.QueryRow(queryCtx, query, req.LoginID).Scan(&resp.ID, &resp.LoginID, &resp.Nickname, &passwordHash)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid login_id or password"})
			return
		} else {
			log.Printf("login query failed: %v", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
			return
		}
	}

	err = bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(req.Password))
	if err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid login_id or password"})
			return
		}
		log.Printf("password compare failed: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
		return
	}

	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		log.Printf("session token generation failed: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
		return
	}
	rawToken := base64.RawURLEncoding.EncodeToString(b)

	sum := sha256.Sum256([]byte(rawToken))
	tokenHash := hex.EncodeToString(sum[:])

	duration := time.Hour * 24 * 7
	expiresAt := time.Now().Add(duration)

	sessionCtx, sessionCancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer sessionCancel()

	insertQuery := `INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3)`

	if _, err := s.pool.Exec(sessionCtx, insertQuery, tokenHash, resp.ID, expiresAt); err != nil {
		log.Printf("session insert failed: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    rawToken,
		Path:     "/",
		Expires:  expiresAt,
		MaxAge:   int(duration.Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   false, // local test only.
	})
	writeJSON(w, http.StatusOK, resp)

}
