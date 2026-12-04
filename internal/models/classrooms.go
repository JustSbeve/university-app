package models

import (
	"database/sql"
	"errors"
)

var ErrNotFound = errors.New("запись не найдена")

type Classroom struct {
	ID       int64
	Number   string
	Building string
	Capacity int
	Type     string
}

type ClassroomRepo struct {
	DB *sql.DB
}

func (r *ClassroomRepo) Create(c *Classroom) error {
	res, err := r.DB.Exec(
		`INSERT INTO classrooms (number, building, capacity, type) VALUES (?, ?, ?, ?)`,
		c.Number, c.Building, c.Capacity, c.Type,
	)
	if err != nil {
		return err
	}
	c.ID, err = res.LastInsertId()
	return err
}

func (r *ClassroomRepo) List() ([]Classroom, error) {
	rows, err := r.DB.Query(
		`SELECT id, number, building, capacity, type FROM classrooms ORDER BY building, number`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []Classroom
	for rows.Next() {
		var c Classroom
		if err := rows.Scan(&c.ID, &c.Number, &c.Building, &c.Capacity, &c.Type); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, rows.Err()
}

func (r *ClassroomRepo) Get(id int64) (*Classroom, error) {
	var c Classroom
	err := r.DB.QueryRow(
		`SELECT id, number, building, capacity, type FROM classrooms WHERE id = ?`, id,
	).Scan(&c.ID, &c.Number, &c.Building, &c.Capacity, &c.Type)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *ClassroomRepo) Update(c *Classroom) error {
	res, err := r.DB.Exec(
		`UPDATE classrooms SET number = ?, building = ?, capacity = ?, type = ? WHERE id = ?`,
		c.Number, c.Building, c.Capacity, c.Type, c.ID,
	)
	if err != nil {
		return err
	}
	return checkAffected(res)
}

func (r *ClassroomRepo) Delete(id int64) error {
	res, err := r.DB.Exec(`DELETE FROM classrooms WHERE id = ?`, id)
	if err != nil {
		return err
	}
	return checkAffected(res)
}

func checkAffected(res sql.Result) error {
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
