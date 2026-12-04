package auth

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func HashPassword(password string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(b), err
}

func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// Store хранит сессии в таблице sessions.
type Store struct {
	DB *sql.DB
}

// Create создаёт сессию и возвращает токен и время истечения.
func (s *Store) Create(userID int64, ttl time.Duration) (string, time.Time, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", time.Time{}, err
	}
	token := hex.EncodeToString(buf)
	exp := time.Now().Add(ttl)

	_, err := s.DB.Exec(
		`INSERT INTO sessions (token, user_id, expires_at) VALUES (?, ?, ?)`,
		token, userID, exp.Unix(),
	)
	return token, exp, err
}

// UserID возвращает id пользователя по токену; sql.ErrNoRows, если сессии нет или она истекла.
func (s *Store) UserID(token string) (int64, error) {
	var id int64
	err := s.DB.QueryRow(
		`SELECT user_id FROM sessions WHERE token = ? AND expires_at > ?`,
		token, time.Now().Unix(),
	).Scan(&id)
	return id, err
}

func (s *Store) Delete(token string) error {
	_, err := s.DB.Exec(`DELETE FROM sessions WHERE token = ?`, token)
	return err
}
