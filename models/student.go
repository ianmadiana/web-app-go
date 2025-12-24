package models

import (
	"errors"
	"sync"
)

// Student represents a student entity
type Student struct {
	ID        int     `json:"id"`
	FirstName string  `json:"firstName"`
	LastName  string  `json:"lastName"`
	Email     string  `json:"email"`
	Age       int     `json:"age"`
	Major     string  `json:"major"`
	GPA       float64 `json:"gpa"`
	IsActive  bool    `json:"isActive"`
}

// In-memory storage
var (
	students   []Student
	nextID     int = 1
	studentsMu sync.RWMutex
)

// Initialize with some sample data
func init() {
	students = []Student{
		{
			ID:        nextID,
			FirstName: "Ian",
			LastName:  "Madiana",
			Email:     "ian.madiana@example.com",
			Age:       28,
			Major:     "Computer Science",
			GPA:       3.75,
			IsActive:  true,
		},
		{
			ID:        nextID + 1,
			FirstName: "Budi",
			LastName:  "Santoso",
			Email:     "budi.santoso@example.com",
			Age:       22,
			Major:     "Information Systems",
			GPA:       3.50,
			IsActive:  true,
		},
		{
			ID:        nextID + 2,
			FirstName: "Siti",
			LastName:  "Nurhaliza",
			Email:     "siti.nurhaliza@example.com",
			Age:       21,
			Major:     "Software Engineering",
			GPA:       3.90,
			IsActive:  true,
		},
	}
	nextID += 3
}

// GetAllStudents returns all students
func GetAllStudents() []Student {
	studentsMu.RLock()
	defer studentsMu.RUnlock()
	return students
}

// GetStudentByID returns a student by ID
func GetStudentByID(id int) (*Student, error) {
	studentsMu.RLock()
	defer studentsMu.RUnlock()

	for i := range students {
		if students[i].ID == id {
			return &students[i], nil
		}
	}
	return nil, errors.New("student not found")
}

// CreateStudent adds a new student
func CreateStudent(student Student) Student {
	studentsMu.Lock()
	defer studentsMu.Unlock()

	student.ID = nextID
	nextID++
	students = append(students, student)
	return student
}

// UpdateStudent updates an existing student
func UpdateStudent(id int, updatedStudent Student) (*Student, error) {
	studentsMu.Lock()
	defer studentsMu.Unlock()

	for i := range students {
		if students[i].ID == id {
			updatedStudent.ID = id
			students[i] = updatedStudent
			return &students[i], nil
		}
	}
	return nil, errors.New("student not found")
}

// DeleteStudent removes a student by ID
func DeleteStudent(id int) error {
	studentsMu.Lock()
	defer studentsMu.Unlock()

	for i := range students {
		if students[i].ID == id {
			students = append(students[:i], students[i+1:]...)
			return nil
		}
	}
	return errors.New("student not found")
}

// GetStats returns statistics about students
func GetStats() map[string]interface{} {
	studentsMu.RLock()
	defer studentsMu.RUnlock()

	totalStudents := len(students)
	activeStudents := 0
	totalGPA := 0.0

	for _, student := range students {
		if student.IsActive {
			activeStudents++
		}
		totalGPA += student.GPA
	}

	avgGPA := 0.0
	if totalStudents > 0 {
		avgGPA = totalGPA / float64(totalStudents)
	}

	return map[string]interface{}{
		"totalStudents":  totalStudents,
		"activeStudents": activeStudents,
		"averageGPA":     avgGPA,
	}
}
