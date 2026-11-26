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

type saveMarkRequest struct {
	StudentID int64   `json:"student_id"`
	SubjectID int64   `json:"subject_id"`
	ExamType  string  `json:"exam_type"`
	Score     float64 `json:"score"`
}

// insert or update an exam mark for a student
func HandleSaveMark(w http.ResponseWriter, r *http.Request) {
	var req saveMarkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.ExamType = strings.TrimSpace(req.ExamType)
	if req.StudentID <= 0 || req.SubjectID <= 0 {
		writeError(w, http.StatusBadRequest, "valid student_id and subject_id are required")
		return
	}
	if req.ExamType != "midterm" && req.ExamType != "final" {
		writeError(w, http.StatusBadRequest, "exam_type must be 'midterm' or 'final'")
		return
	}
	if req.Score < 0 || req.Score > 100 {
		writeError(w, http.StatusBadRequest, "score must be between 0 and 100")
		return
	}

	if err := db.SaveMark(req.StudentID, req.SubjectID, req.ExamType, req.Score); err != nil {
		writeError(w, http.StatusBadRequest, "failed to save mark: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, models.Mark{
		StudentID:   req.StudentID,
		SubjectID:   req.SubjectID,
		ExamType:    req.ExamType,
		Score:       req.Score,
		LetterGrade: db.CalculateLetterGrade(req.Score),
	})
}

// fetch marks for a subject or filtered by exam type
func HandleGetMarks(w http.ResponseWriter, r *http.Request) {
	subjectIDParam := strings.TrimSpace(r.URL.Query().Get("subject_id"))
	subjectID, err := strconv.Atoi(subjectIDParam)
	if err != nil || subjectID <= 0 {
		writeError(w, http.StatusBadRequest, "valid subject_id is required")
		return
	}

	examType := strings.TrimSpace(r.URL.Query().Get("exam_type"))
	if examType != "" && examType != "midterm" && examType != "final" {
		writeError(w, http.StatusBadRequest, "exam_type must be 'midterm' or 'final'")
		return
	}

	marks, err := db.GetMarksBySubject(int64(subjectID), examType)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to fetch marks")
		return
	}

	writeJSON(w, http.StatusOK, marks)
}
