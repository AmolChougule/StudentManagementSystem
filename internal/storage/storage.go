package storage

import "github.com/AmolChougule/StudentManagmentSystem/internal/types"

// Using Interfases to abstract storage operations
type Storage interface {
	CreateStudent(name string, age int, email string) (int64, error)
	GetStudentByID(id int64) (types.Student, error)
}
