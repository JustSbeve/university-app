package db

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

func Open(path string) (*sql.DB, error) {
	conn, err := sql.Open("sqlite", path+"?_pragma=foreign_keys(1)")
	if err != nil {
		return nil, err
	}
	// для учебного проекта одного соединения достаточно и меньше проблем с блокировками
	conn.SetMaxOpenConns(1)

	if err := conn.Ping(); err != nil {
		return nil, err
	}
	if err := migrate(conn); err != nil {
		return nil, err
	}
	return conn, nil
}

func migrate(conn *sql.DB) error {
	_, err := conn.Exec(schema)
	return err
}

const schema = `
CREATE TABLE IF NOT EXISTS students (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	full_name  TEXT NOT NULL,
	group_name TEXT NOT NULL,
	email      TEXT NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS classrooms (
	id       INTEGER PRIMARY KEY AUTOINCREMENT,
	number   TEXT NOT NULL,
	building TEXT NOT NULL,
	capacity INTEGER NOT NULL CHECK (capacity > 0),
	type     TEXT NOT NULL,
	UNIQUE (building, number)
);

CREATE TABLE IF NOT EXISTS users (
	id            INTEGER PRIMARY KEY AUTOINCREMENT,
	login         TEXT NOT NULL UNIQUE,
	password_hash TEXT NOT NULL,
	role          TEXT NOT NULL CHECK (role IN ('admin', 'client')),
	student_id    INTEGER REFERENCES students(id) ON DELETE SET NULL
);

CREATE TABLE IF NOT EXISTS lectures (
	id           INTEGER PRIMARY KEY AUTOINCREMENT,
	classroom_id INTEGER NOT NULL REFERENCES classrooms(id) ON DELETE CASCADE,
	subject      TEXT NOT NULL,
	teacher      TEXT NOT NULL,
	date         TEXT NOT NULL,
	lect_number  INTEGER NOT NULL CHECK (lect_number BETWEEN 1 AND 6),
	UNIQUE (classroom_id, date, lect_number)
);

CREATE TABLE IF NOT EXISTS lecture_students (
	lecture_id INTEGER NOT NULL REFERENCES lectures(id) ON DELETE CASCADE,
	student_id INTEGER NOT NULL REFERENCES students(id) ON DELETE CASCADE,
	PRIMARY KEY (lecture_id, student_id)
);

CREATE TABLE IF NOT EXISTS sessions (
	token      TEXT PRIMARY KEY,
	user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	expires_at INTEGER NOT NULL
);
`
