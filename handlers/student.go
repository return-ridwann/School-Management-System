package handlers

import (
	"database/sql"
	"errors"
	"net/http"

	"sms/db"
	"sms/models"
)

// resolve the student profile for the logged-in user
func getLoggedInStudent(w http.ResponseWriter, r *http.Request) (*models.Student, bool) {
	sess, ok := GetSessionFromRequest(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return nil, false
	}

	student, err := db.GetStudentByUserID(int64(sess.UserID))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeJSONError(w, http.StatusNotFound, "student profile not found")
			return nil, false
		}
		writeJSONError(w, http.StatusInternalServerError, "failed to load student profile")
		return nil, false
	}
	return student, true
}

// return logged-in student profile
func HandleGetMyProfile(w http.ResponseWriter, r *http.Request) {
	student, ok := getLoggedInStudent(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, student)
}

// return logged-in student attendance records and summary
func HandleGetMyAttendance(w http.ResponseWriter, r *http.Request) {
	student, ok := getLoggedInStudent(w, r)
	if !ok {
		return
	}

	records, percentage, presentDays, totalDays, err := db.GetAttendanceByStudentID(student.ID)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to load attendance")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"records":               records,
		"total_days":            totalDays,
		"present_days":          presentDays,
		"attendance_percentage": percentage,
	})
}

// return logged-in student marks with subject names and letter grades
func HandleGetMyMarks(w http.ResponseWriter, r *http.Request) {
	student, ok := getLoggedInStudent(w, r)
	if !ok {
		return
	}

	marks, err := db.GetMarksByStudentID(student.ID)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to load marks")
		return
	}

	writeJSON(w, http.StatusOK, marks)
}
