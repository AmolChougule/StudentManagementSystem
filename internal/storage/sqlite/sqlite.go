package sqlite

import (
	"database/sql"
	"fmt"

	"github.com/AmolChougule/StudentManagmentSystem/internal/config"
	"github.com/AmolChougule/StudentManagmentSystem/internal/types"
	_ "github.com/mattn/go-sqlite3"
)

type Sqlite struct {
	Db *sql.DB
}

func New(cfg *config.Config) (*Sqlite, error) {

	db, err := sql.Open("sqlite3", cfg.StoragePath)
	if err != nil {
		return nil, err
	}

	_, errs := db.Exec(`CREATE TABLE IF NOT EXISTS students (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT,
	email TEXT,
	age INTEGER
	)`)

	if errs != nil {
		return nil, err
	}

	return &Sqlite{Db: db}, nil
}

func (s *Sqlite) CreateStudent(name string, age int, email string) (int64, error) {

	result, err := s.Db.Exec("INSERT INTO students (name, age, email) VALUES (?, ?, ?)", name, age, email)
	if err != nil {
		return 0, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	return id, nil
}

func (s *Sqlite) GetStudentByID(id int64) (types.Student, error) {
	// Implementation for retrieving a student by ID can be added here
	stmt, err := s.Db.Prepare("SELECT id, name, age, email FROM students WHERE id = ?")
	if err != nil {
		return types.Student{}, fmt.Errorf("query error: %w", err)
	}

	defer stmt.Close()

	var student types.Student
	err = stmt.QueryRow(id).Scan(&student.Id, &student.Name, &student.Age, &student.Email)
	if err != nil {
		if err == sql.ErrNoRows {
			return types.Student{}, fmt.Errorf("student not found with id %d", id)
		}

		return types.Student{}, fmt.Errorf("scan error: %w", err)
	}
	return student, nil
}
