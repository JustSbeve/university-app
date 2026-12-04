package models

import "database/sql"

type Lecture struct {
	ID          int64
	ClassroomID int64
	Subject     string
	Teacher     string
	Date        string // YYYY-MM-DD
	LectNumber  int

	// поля для отображения (подтягиваются из classrooms и lecture_students)
	Building string
	Room     string
	Capacity int
	Enrolled int
}

type LectureRepo struct {
	DB *sql.DB
}

func (r *LectureRepo) Create(l *Lecture) error {
	res, err := r.DB.Exec(
		`INSERT INTO lectures (classroom_id, subject, teacher, date, lect_number) VALUES (?, ?, ?, ?, ?)`,
		l.ClassroomID, l.Subject, l.Teacher, l.Date, l.LectNumber,
	)
	if err != nil {
		return err
	}
	l.ID, err = res.LastInsertId()
	return err
}

func (r *LectureRepo) List() ([]Lecture, error) {
	rows, err := r.DB.Query(`
		SELECT l.id, l.classroom_id, l.subject, l.teacher, l.date, l.lect_number,
		       c.building, c.number, c.capacity,
		       (SELECT COUNT(*) FROM lecture_students ls WHERE ls.lecture_id = l.id)
		FROM lectures l
		JOIN classrooms c ON c.id = l.classroom_id
		ORDER BY l.date, l.lect_number, c.building, c.number`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []Lecture
	for rows.Next() {
		var l Lecture
		if err := rows.Scan(&l.ID, &l.ClassroomID, &l.Subject, &l.Teacher, &l.Date, &l.LectNumber,
			&l.Building, &l.Room, &l.Capacity, &l.Enrolled); err != nil {
			return nil, err
		}
		list = append(list, l)
	}
	return list, rows.Err()
}

func (r *LectureRepo) Delete(id int64) error {
	res, err := r.DB.Exec(`DELETE FROM lectures WHERE id = ?`, id)
	if err != nil {
		return err
	}
	return checkAffected(res)
}
