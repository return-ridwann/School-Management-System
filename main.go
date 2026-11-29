package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"sms/db"
	"sms/handlers"
)

// send JSON response
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Println("writeJSON error:", err)
	}
}

// check if server and db are healthy
func handleHealth(w http.ResponseWriter, r *http.Request) {
	if err := db.DB.Ping(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"status": "error",
			"db":     "disconnected",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
		"db":     "connected",
	})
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

	mux := http.NewServeMux()

	// Health check endpoint
	mux.HandleFunc("GET /api/health", handleHealth)

	// Auth endpoints
	mux.HandleFunc("POST /api/login", handlers.HandleLogin)
	mux.HandleFunc("POST /api/logout", handlers.HandleLogout)
	mux.HandleFunc("GET /api/me", handlers.HandleMe)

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
	mux.HandleFunc("GET /api/students", handlers.RequireRole(handlers.HandleGetStudents, "admin", "teacher"))
	mux.HandleFunc("POST /api/students", handlers.RequireRole(handlers.HandleCreateStudent, "admin"))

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

	// redirect root to login page
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/login.html", http.StatusSeeOther)
	})

	// serve static files from directory
	fs := http.FileServer(http.Dir("./static"))
	mux.Handle("/", fs)

	fmt.Println("Server running on http://localhost:8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
