package models

import (
	"database/sql"
	"errors"
)

type Student struct {
	ID        int64
	FullName  string
	GroupName string
	Email     string
}

type StudentRepo struct {
	DB *sql.DB
}

func (r *StudentRepo) Create(s *Student) error {
	res, err := r.DB.Exec(
		`INSERT INTO students (full_name, group_name, email) VALUES (?, ?, ?)`,
		s.FullName, s.GroupName, s.Email,
	)
	if err != nil {
		return err
	}
	s.ID, err = res.LastInsertId()
	return err
}

func (r *StudentRepo) List() ([]Student, error) {
	rows, err := r.DB.Query(
		`SELECT id, full_name, group_name, email FROM students ORDER BY group_name, full_name`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []Student
	for rows.Next() {
		var s Student
		if err := rows.Scan(&s.ID, &s.FullName, &s.GroupName, &s.Email); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, rows.Err()
}

func (r *StudentRepo) Get(id int64) (*Student, error) {
	var s Student
	err := r.DB.QueryRow(
		`SELECT id, full_name, group_name, email FROM students WHERE id = ?`, id,
	).Scan(&s.ID, &s.FullName, &s.GroupName, &s.Email)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *StudentRepo) Update(s *Student) error {
	res, err := r.DB.Exec(
		`UPDATE students SET full_name = ?, group_name = ?, email = ? WHERE id = ?`,
		s.FullName, s.GroupName, s.Email, s.ID,
	)
	if err != nil {
		return err
	}
	return checkAffected(res)
}

// Delete удаляет студента вместе с его учётной записью клиента.
func (r *StudentRepo) Delete(id int64) error {
	tx, err := r.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`DELETE FROM users WHERE student_id = ? AND role = 'client'`, id); err != nil {
		return err
	}
	res, err := tx.Exec(`DELETE FROM students WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if err := checkAffected(res); err != nil {
		return err
	}
	return tx.Commit()
}
