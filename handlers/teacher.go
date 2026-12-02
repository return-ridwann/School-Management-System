package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"sms/db"
	"sms/models"
)

// get class attendance for a date
func HandleGetAttendance(w http.ResponseWriter, r *http.Request) {
	classIDParam := strings.TrimSpace(r.URL.Query().Get("class_id"))
	classID, err := strconv.Atoi(classIDParam)
	if err != nil || classID <= 0 {
		writeError(w, http.StatusBadRequest, "valid class_id is required")
		return
	}

	date := strings.TrimSpace(r.URL.Query().Get("date"))
	if date == "" {
		writeError(w, http.StatusBadRequest, "date is required (YYYY-MM-DD)")
		return
	}
	if _, err := time.Parse("2006-01-02", date); err != nil {
		writeError(w, http.StatusBadRequest, "date must be in YYYY-MM-DD format")
		return
	}

	records, err := db.GetAttendanceByClassAndDate(int64(classID), date)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to fetch attendance")
		return
	}

	writeJSON(w, http.StatusOK, records)
}

// save or update batch attendance records for a date
func HandleSaveAttendance(w http.ResponseWriter, r *http.Request) {
	sess, ok := GetSessionFromRequest(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req models.SaveAttendanceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.Date = strings.TrimSpace(req.Date)
	if req.Date == "" || len(req.Records) == 0 {
		writeError(w, http.StatusBadRequest, "date and records are required")
		return
	}
	if _, err := time.Parse("2006-01-02", req.Date); err != nil {
		writeError(w, http.StatusBadRequest, "date must be in YYYY-MM-DD format")
		return
	}

	if err := db.SaveAttendanceBatch(req.Date, int64(sess.UserID), req.Records); err != nil {
		writeError(w, http.StatusBadRequest, "failed to save attendance: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"message": "attendance saved",
	})
}

