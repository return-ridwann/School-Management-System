package main

import (
	"fmt"
	"log"
	"net/http"

	"sms/db"
	"sms/handlers"
)

// all api routes and static files, shared by main and the tests
func newRouter() *http.ServeMux {
	mux := http.NewServeMux()

	// Health check endpoint
	mux.HandleFunc("GET /api/health", handlers.HandleHealth)

	// Auth endpoints
	mux.HandleFunc("POST /api/login", handlers.HandleLogin)
	mux.HandleFunc("POST /api/logout", handlers.HandleLogout)
	mux.HandleFunc("GET /api/me", handlers.HandleMe)

	// Dashboard stats endpoint
	mux.HandleFunc("GET /api/stats", handlers.RequireRole(handlers.HandleGetStats, "admin"))

	// Class & Subject endpoints
	mux.HandleFunc("GET /api/classes", handlers.RequireRole(handlers.HandleGetClasses, "admin", "teacher", "student"))
	mux.HandleFunc("POST /api/classes", handlers.RequireRole(handlers.HandleCreateClass, "admin"))
	mux.HandleFunc("DELETE /api/classes/{id}", handlers.RequireRole(handlers.HandleDeleteClass, "admin"))
	mux.HandleFunc("GET /api/subjects", handlers.RequireRole(handlers.HandleGetSubjects, "admin", "teacher", "student"))
	mux.HandleFunc("POST /api/subjects", handlers.RequireRole(handlers.HandleCreateSubject, "admin"))
	mux.HandleFunc("DELETE /api/subjects/{id}", handlers.RequireRole(handlers.HandleDeleteSubject, "admin"))

	// Teacher & Student registration endpoints
	mux.HandleFunc("GET /api/teachers", handlers.RequireRole(handlers.HandleGetTeachers, "admin"))
	mux.HandleFunc("POST /api/teachers", handlers.RequireRole(handlers.HandleCreateTeacher, "admin"))
	mux.HandleFunc("PUT /api/teachers/{id}", handlers.RequireRole(handlers.HandleUpdateTeacher, "admin"))
	mux.HandleFunc("DELETE /api/teachers/{id}", handlers.RequireRole(handlers.HandleDeleteTeacher, "admin"))
	mux.HandleFunc("GET /api/students", handlers.RequireRole(handlers.HandleGetStudents, "admin", "teacher"))
	mux.HandleFunc("POST /api/students", handlers.RequireRole(handlers.HandleCreateStudent, "admin"))
	mux.HandleFunc("PUT /api/students/{id}", handlers.RequireRole(handlers.HandleUpdateStudent, "admin"))
	mux.HandleFunc("DELETE /api/students/{id}", handlers.RequireRole(handlers.HandleDeleteStudent, "admin"))

	// Attendance endpoints
	mux.HandleFunc("GET /api/attendance", handlers.RequireRole(handlers.HandleGetAttendance, "admin", "teacher"))
	mux.HandleFunc("POST /api/attendance", handlers.RequireRole(handlers.HandleSaveAttendance, "admin", "teacher"))

	// Marks endpoints
	mux.HandleFunc("GET /api/marks", handlers.RequireRole(handlers.HandleGetMarks, "admin", "teacher"))
	mux.HandleFunc("POST /api/marks", handlers.RequireRole(handlers.HandleSaveMark, "admin", "teacher"))

	// Notice board endpoints
	mux.HandleFunc("GET /api/notices", handlers.RequireRole(handlers.HandleGetNotices, "admin", "teacher", "student"))
	mux.HandleFunc("POST /api/notices", handlers.RequireRole(handlers.HandleCreateNotice, "admin", "teacher"))
	mux.HandleFunc("DELETE /api/notices/{id}", handlers.RequireRole(handlers.HandleDeleteNotice, "admin"))

	// Student portal endpoints
	mux.HandleFunc("GET /api/my-profile", handlers.RequireRole(handlers.HandleGetMyProfile, "student"))
	mux.HandleFunc("GET /api/my-attendance", handlers.RequireRole(handlers.HandleGetMyAttendance, "student"))
	mux.HandleFunc("GET /api/my-marks", handlers.RequireRole(handlers.HandleGetMyMarks, "student"))

	// redirect root to the user's dashboard, or login if not signed in
	mux.HandleFunc("GET /{$}", handlers.HandleRoot)

	// serve static files from directory
	fs := http.FileServer(http.Dir("./static"))
	mux.Handle("/", fs)

	return mux
}

func main() {
	// connect to sqlite database
	if err := db.InitDB("school.db"); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.DB.Close()

	// seed default admin if needed
	if err := db.SeedAdmin(db.DB); err != nil {
		log.Fatalf("Failed to seed admin: %v", err)
	}

	// fill demo data on a fresh db
	if err := db.SeedDemoData(db.DB); err != nil {
		log.Printf("Warning: failed to seed demo data: %v", err)
	}

	fmt.Println("Server running on http://localhost:8080")
	if err := http.ListenAndServe(":8080", newRouter()); err != nil {
		log.Fatal(err)
	}
}
