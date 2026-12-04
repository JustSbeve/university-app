package models

import (
	"database/sql"
	"errors"
)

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

var (
	ErrAlreadyEnrolled = errors.New("вы уже записаны на эту лекцию")
	ErrLectureFull     = errors.New("мест больше нет")
	ErrTimeConflict    = errors.New("у вас уже есть лекция в это время")
)

// Enroll записывает студента на лекцию с проверками
func (r *LectureRepo) Enroll(lectureID, studentID int64) error {
	tx, err := r.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var date string
	var lectNumber, capacity, enrolled int
	err = tx.QueryRow(`
		SELECT l.date, l.lect_number, c.capacity,
		       (SELECT COUNT(*) FROM lecture_students WHERE lecture_id = l.id)
		FROM lectures l JOIN classrooms c ON c.id = l.classroom_id
		WHERE l.id = ?`, lectureID).Scan(&date, &lectNumber, &capacity, &enrolled)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}

	var n int
	if err := tx.QueryRow(
		`SELECT COUNT(*) FROM lecture_students WHERE lecture_id = ? AND student_id = ?`,
		lectureID, studentID).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return ErrAlreadyEnrolled
	}

	if enrolled >= capacity {
		return ErrLectureFull
	}

	if err := tx.QueryRow(`
		SELECT COUNT(*) FROM lecture_students ls
		JOIN lectures l ON l.id = ls.lecture_id
		WHERE ls.student_id = ? AND l.date = ? AND l.lect_number = ?`,
		studentID, date, lectNumber).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return ErrTimeConflict
	}

	if _, err := tx.Exec(
		`INSERT INTO lecture_students (lecture_id, student_id) VALUES (?, ?)`,
		lectureID, studentID); err != nil {
		return err
	}
	return tx.Commit()
}

// Cancel отменяет запись студента на лекцию
func (r *LectureRepo) Cancel(lectureID, studentID int64) error {
	_, err := r.DB.Exec(
		`DELETE FROM lecture_students WHERE lecture_id = ? AND student_id = ?`,
		lectureID, studentID)
	return err
}

// EnrolledSet возвращает множество id лекций, на которые записан студент
func (r *LectureRepo) EnrolledSet(studentID int64) (map[int64]bool, error) {
	rows, err := r.DB.Query(
		`SELECT lecture_id FROM lecture_students WHERE student_id = ?`, studentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	set := map[int64]bool{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		set[id] = true
	}
	return set, rows.Err()
}

// ListForStudent возвращает лекции, на которые записан студент.
func (r *LectureRepo) ListForStudent(studentID int64) ([]Lecture, error) {
	rows, err := r.DB.Query(`
		SELECT l.id, l.classroom_id, l.subject, l.teacher, l.date, l.lect_number,
		       c.building, c.number, c.capacity,
		       (SELECT COUNT(*) FROM lecture_students x WHERE x.lecture_id = l.id)
		FROM lecture_students ls
		JOIN lectures l ON l.id = ls.lecture_id
		JOIN classrooms c ON c.id = l.classroom_id
		WHERE ls.student_id = ?
		ORDER BY l.date, l.lect_number`, studentID)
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
