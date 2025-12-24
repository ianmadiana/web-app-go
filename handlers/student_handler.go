package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"web-app-go/models"
)

// GetAllStudents handles GET /api/students
func GetAllStudents(w http.ResponseWriter, r *http.Request) {
	students := models.GetAllStudents()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(students)
}

// GetStudent handles GET /api/students/:id
func GetStudent(w http.ResponseWriter, r *http.Request) {
	// Extract ID from URL path
	idStr := strings.TrimPrefix(r.URL.Path, "/api/students/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid student ID", http.StatusBadRequest)
		return
	}

	student, err := models.GetStudentByID(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(student)
}

// CreateStudent handles POST /api/students
func CreateStudent(w http.ResponseWriter, r *http.Request) {
	var student models.Student
	if err := json.NewDecoder(r.Body).Decode(&student); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validation
	if student.FirstName == "" || student.LastName == "" || student.Email == "" {
		http.Error(w, "First name, last name, and email are required", http.StatusBadRequest)
		return
	}

	if student.Age < 17 || student.Age > 100 {
		http.Error(w, "Age must be between 17 and 100", http.StatusBadRequest)
		return
	}

	if student.GPA < 0.0 || student.GPA > 4.0 {
		http.Error(w, "GPA must be between 0.0 and 4.0", http.StatusBadRequest)
		return
	}

	createdStudent := models.CreateStudent(student)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(createdStudent)
}

// UpdateStudent handles PUT /api/students/:id
func UpdateStudent(w http.ResponseWriter, r *http.Request) {
	// Extract ID from URL path
	idStr := strings.TrimPrefix(r.URL.Path, "/api/students/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid student ID", http.StatusBadRequest)
		return
	}

	var student models.Student
	if err := json.NewDecoder(r.Body).Decode(&student); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validation
	if student.FirstName == "" || student.LastName == "" || student.Email == "" {
		http.Error(w, "First name, last name, and email are required", http.StatusBadRequest)
		return
	}

	if student.Age < 17 || student.Age > 100 {
		http.Error(w, "Age must be between 17 and 100", http.StatusBadRequest)
		return
	}

	if student.GPA < 0.0 || student.GPA > 4.0 {
		http.Error(w, "GPA must be between 0.0 and 4.0", http.StatusBadRequest)
		return
	}

	updatedStudent, err := models.UpdateStudent(id, student)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(updatedStudent)
}

// DeleteStudent handles DELETE /api/students/:id
func DeleteStudent(w http.ResponseWriter, r *http.Request) {
	// Extract ID from URL path
	idStr := strings.TrimPrefix(r.URL.Path, "/api/students/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid student ID", http.StatusBadRequest)
		return
	}

	if err := models.DeleteStudent(id); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// GetStats handles GET /api/stats
func GetStats(w http.ResponseWriter, r *http.Request) {
	stats := models.GetStats()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}
