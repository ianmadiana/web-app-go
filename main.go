package main

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"web-app-go/handlers"
	"web-app-go/middleware"
)

// Logger middleware
func loggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.Path)
		next(w, r)
	}
}

// CORS middleware
func corsMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next(w, r)
	}
}

// Router for /api/students/:id
func studentIDRouter(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		handlers.GetStudent(w, r)
	case "PUT":
		handlers.UpdateStudent(w, r)
	case "DELETE":
		handlers.DeleteStudent(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// Router for /api/students
func studentsRouter(w http.ResponseWriter, r *http.Request) {
	// Check if there's an ID in the path
	path := strings.TrimPrefix(r.URL.Path, "/api/students")
	
	// If path has content after /api/students (like /123), route to studentIDRouter
	if path != "" && path != "/" {
		studentIDRouter(w, r)
		return
	}

	switch r.Method {
	case "GET":
		handlers.GetAllStudents(w, r)
	case "POST":
		handlers.CreateStudent(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func main() {
	// Serve static files
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	// Page routes
	http.HandleFunc("/", loggingMiddleware(handlers.ServePage("index.html")))
	http.HandleFunc("/students", loggingMiddleware(handlers.ServePage("students.html")))
	http.HandleFunc("/students/add", loggingMiddleware(handlers.ServePage("add-student.html")))
	http.HandleFunc("/students/edit", loggingMiddleware(handlers.ServePage("edit-student.html")))
	http.HandleFunc("/logs", loggingMiddleware(handlers.ServePage("logs.html")))

	// API routes
	http.HandleFunc("/api/students", loggingMiddleware(middleware.ActivityLogger(corsMiddleware(http.HandlerFunc(studentsRouter)))))
	http.HandleFunc("/api/students/", loggingMiddleware(middleware.ActivityLogger(corsMiddleware(http.HandlerFunc(studentsRouter)))))
	http.HandleFunc("/api/stats", loggingMiddleware(middleware.ActivityLogger(corsMiddleware(handlers.GetStats))))
	http.HandleFunc("/api/logs", loggingMiddleware(corsMiddleware(handlers.GetAllActivityLogs)))

	// Start server
	port := ":8080"
	fmt.Printf("🚀 Server started at http://localhost%s\n", port)
	fmt.Println("📚 Student Management System")
	fmt.Println("-----------------------------------")
	fmt.Println("Dashboard: http://localhost:8080")
	fmt.Println("Students:  http://localhost:8080/students")
	fmt.Println("-----------------------------------")

	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatal(err)
	}
}
