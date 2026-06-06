package services

import (
	"container-orchestrator/models"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
)

type AuthService struct {
	DB *sql.DB
}

func NewAuthService(db *sql.DB) *AuthService {
	return &AuthService{DB: db}
}

func (s *AuthService) Authenticate(username, password string) (*models.User, error) {
	hash := hashPassword(password)
	user := &models.User{}
	err := s.DB.QueryRow(
		"SELECT id, username, role FROM users WHERE username = ? AND password = ?",
		username, hash,
	).Scan(&user.ID, &user.Username, &user.Role)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func hashPassword(password string) string {
	h := sha256.New()
	h.Write([]byte(password))
	return hex.EncodeToString(h.Sum(nil))
}