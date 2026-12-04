package models

import (
	"database/sql"
	"errors"
)

type User struct {
	ID           int64
	Login        string
	PasswordHash string
	Role         string // "admin" или "client"
	StudentID    sql.NullInt64
}

type UserRepo struct {
	DB *sql.DB
}

// CreateClient в одной транзакции создаёт студента и учётную запись клиента.
func (r *UserRepo) CreateClient(login, hash string, s *Student) error {
	tx, err := r.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// внутри транзакции работаем только через tx (в пуле всего одно соединение)
	res, err := tx.Exec(
		`INSERT INTO students (full_name, group_name, email) VALUES (?, ?, ?)`,
		s.FullName, s.GroupName, s.Email,
	)
	if err != nil {
		return err
	}
	s.ID, err = res.LastInsertId()
	if err != nil {
		return err
	}

	_, err = tx.Exec(
		`INSERT INTO users (login, password_hash, role, student_id) VALUES (?, ?, 'client', ?)`,
		login, hash, s.ID,
	)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (r *UserRepo) CreateAdmin(login, hash string) error {
	_, err := r.DB.Exec(
		`INSERT INTO users (login, password_hash, role) VALUES (?, ?, 'admin')`,
		login, hash,
	)
	return err
}

func (r *UserRepo) AdminExists() (bool, error) {
	var n int
	err := r.DB.QueryRow(`SELECT COUNT(*) FROM users WHERE role = 'admin'`).Scan(&n)
	return n > 0, err
}

func (r *UserRepo) GetByLogin(login string) (*User, error) {
	return r.getOne(`WHERE login = ?`, login)
}

func (r *UserRepo) GetByID(id int64) (*User, error) {
	return r.getOne(`WHERE id = ?`, id)
}

func (r *UserRepo) getOne(where string, arg any) (*User, error) {
	var u User
	err := r.DB.QueryRow(
		`SELECT id, login, password_hash, role, student_id FROM users `+where, arg,
	).Scan(&u.ID, &u.Login, &u.PasswordHash, &u.Role, &u.StudentID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}
func (r *UserRepo) UpdatePassword(id int64, hash string) error {
	res, err := r.DB.Exec(`UPDATE users SET password_hash = ? WHERE id = ?`, hash, id)
	if err != nil {
		return err
	}
	return checkAffected(res)
}
