package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

type registerRequest struct {
	LoginID   string  `json:"login_id"`
	Email     string  `json:"email"`
	Nickname  string  `json:"nickname"`
	BirthDate string  `json:"birth_date"`
	Sexuality *string `json:"sexuality"`
	Password  string  `json:"password"`
}

type registerResponse struct {
	ID        int64     `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	LoginID   string    `json:"login_id"`
	Email     string    `json:"email"`
	Nickname  string    `json:"nickname"`
	BirthDate string    `json:"birth_date"`
	Sexuality *string   `json:"sexuality"`
}

func (s *server) handleRegister(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var req registerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}

	req.LoginID = strings.TrimSpace(req.LoginID)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.Nickname = strings.TrimSpace(req.Nickname)
	req.BirthDate = strings.TrimSpace(req.BirthDate)

	if req.Sexuality != nil {
		trimmed := strings.TrimSpace(*req.Sexuality)
		if trimmed == "" {
			req.Sexuality = nil
		} else {
			req.Sexuality = &trimmed
		}
	}

	if req.LoginID == "" || utf8.RuneCountInString(req.LoginID) > 20 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "login_id must be 1 to 20 characters"})
		return
	}
	if req.Email == "" || utf8.RuneCountInString(req.Email) > 255 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "email must be 1 to 254 characters"})
		return
	}
	if addr, err := mail.ParseAddress(req.Email); err != nil || addr.Address != req.Email {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid email format"})
		return
	}
	if req.Nickname == "" || utf8.RuneCountInString(req.Nickname) > 20 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "nickname must be 1 to 20 characters"})
		return
	}
	birthDate, err := time.Parse("2006-01-02", req.BirthDate)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "birth_date must be YYYY-MM-DD"})
		return
	}
	if utf8.RuneCountInString(req.Password) < 8 || len(req.Password) > 72 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "password must be at least 8 characters and at most 72 bytes"})
		return
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("password hash failed: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
		return
	}

	queryCtx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	query := `
            INSERT INTO users (login_id, email, nickname, birth_date, sexuality, password_hash)
            VALUES ($1, $2, $3, $4, $5, $6) 
            RETURNING id, created_at, login_id, email, nickname, sexuality
           `
	var resp registerResponse
	err = s.pool.QueryRow(
		queryCtx,
		query,
		req.LoginID,
		req.Email,
		req.Nickname,
		birthDate,
		req.Sexuality,
		string(passwordHash),
	).Scan(
		&resp.ID,
		&resp.CreatedAt,
		&resp.LoginID,
		&resp.Email,
		&resp.Nickname,
		&resp.Sexuality,
	)
	if err != nil {
		// PostgreSQL Error Code 23505 → Return 409 Conflict
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			msg := "login_id or email is already registered"
			if strings.Contains(pgErr.ConstraintName, "login_id") {
				msg = "login_id is already registered"
			} else if strings.Contains(pgErr.ConstraintName, "email") {
				msg = "email is already registered"
			}
			writeJSON(w, http.StatusConflict, map[string]string{"error": msg})
			return
		}

		log.Printf("register query failed: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "database error"})
		return
	}

	resp.BirthDate = birthDate.Format("2006-01-02")

	writeJSON(w, http.StatusCreated, resp)
}
