package main

import (
	"crypto/sha256"
	"encoding/hex"
	"time"
)

func hashSessionToken(rawToken string) string {
	sum := sha256.Sum256([]byte(rawToken))
	return hex.EncodeToString(sum[:])
}

const sessionDuration = time.Hour * 24 * 7 // 1week

const sessionCookieName = "session_token"
