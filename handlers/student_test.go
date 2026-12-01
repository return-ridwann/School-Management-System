package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"sms/db"
	"sms/models"
)

func TestStudentPortalHandlers(t *testing.T) {
	testDB := setupTestDB(t)
	defer testDB.Close()

	classID, err := db.CreateClass("Grade 11 - A", "301")
	if err != nil {
		t.Fatalf("failed to create class: %v", err)
	}
	teacherID, err := db.CreateTeacher("Mr. Brown", "brown@school.edu", "pass123")
	if err != nil {
		t.Fatalf("failed to create teacher: %v", err)
	}
	subjectID, err := db.CreateSubject("Chemistry", "CHEM101", classID, teacherID)
	if err != nil {
		t.Fatalf("failed to create subject: %v", err)
	}
	studentID, err := db.CreateStudent("Sara Student", "sara@school.edu", "pass123", classID, 12, "555-3333")
	if err != nil {
		t.Fatalf("failed to create student: %v", err)
	}

	user, err := db.GetUserByEmail("sara@school.edu")
	if err != nil {
		t.Fatalf("failed to get student user: %v", err)
	}

	studentToken := "student-portal-token"
	sessionMutex.Lock()
	sessions[studentToken] = Session{
		UserID:    int(user.ID),
		Role:      "student",
		FullName:  user.FullName,
		ExpiresAt: time.Now().Add(1 * time.Hour),
	}
	sessionMutex.Unlock()

	// 1. Profile endpoint
	reqProf := httptest.NewRequest("GET", "/api/my-profile", nil)
	reqProf.AddCookie(&http.Cookie{Name: "session_token", Value: studentToken})
	rrProf := httptest.NewRecorder()
	HandleGetMyProfile(rrProf, reqProf)
	if rrProf.Code != http.StatusOK {
		t.Fatalf("expected 200 for my-profile, got %d: %s", rrProf.Code, rrProf.Body.String())
	}

	var profile models.Student
	if err := json.NewDecoder(rrProf.Body).Decode(&profile); err != nil {
		t.Fatalf("failed to decode profile: %v", err)
	}
	if profile.ID != studentID || profile.ClassName != "Grade 11 - A" || profile.RollNumber != 12 {
		t.Fatalf("unexpected profile: %+v", profile)
	}

	// 2. Empty attendance -> 0%
	reqAttEmpty := httptest.NewRequest("GET", "/api/my-attendance", nil)
	reqAttEmpty.AddCookie(&http.Cookie{Name: "session_token", Value: studentToken})
	rrAttEmpty := httptest.NewRecorder()
	HandleGetMyAttendance(rrAttEmpty, reqAttEmpty)
	if rrAttEmpty.Code != http.StatusOK {
		t.Fatalf("expected 200 for empty attendance, got %d", rrAttEmpty.Code)
	}

	// 3. Add attendance (1 present, 1 absent -> 50%) and marks (85 -> A+)
	if err := db.SaveAttendanceBatch("2026-12-01", teacherID, []models.AttendanceRecord{{StudentID: studentID, Status: "present"}}); err != nil {
		t.Fatalf("failed to save attendance 1: %v", err)
	}
	if err := db.SaveAttendanceBatch("2026-12-02", teacherID, []models.AttendanceRecord{{StudentID: studentID, Status: "absent"}}); err != nil {
		t.Fatalf("failed to save attendance 2: %v", err)
	}
	if err := db.SaveMark(studentID, subjectID, "midterm", 85.0); err != nil {
		t.Fatalf("failed to save mark: %v", err)
	}

	reqAtt := httptest.NewRequest("GET", "/api/my-attendance", nil)
	reqAtt.AddCookie(&http.Cookie{Name: "session_token", Value: studentToken})
	rrAtt := httptest.NewRecorder()
	HandleGetMyAttendance(rrAtt, reqAtt)
	if rrAtt.Code != http.StatusOK {
		t.Fatalf("expected 200 for my-attendance, got %d", rrAtt.Code)
	}

	var attResp struct {
		Records              []models.AttendanceRecord `json:"records"`
		TotalDays            int                       `json:"total_days"`
		PresentDays          int                       `json:"present_days"`
		AttendancePercentage float64                   `json:"attendance_percentage"`
	}
	if err := json.NewDecoder(rrAtt.Body).Decode(&attResp); err != nil {
		t.Fatalf("failed to decode attendance response: %v", err)
	}
	if attResp.TotalDays != 2 || attResp.PresentDays != 1 || attResp.AttendancePercentage != 50.0 || len(attResp.Records) != 2 {
		t.Fatalf("unexpected attendance summary: %+v", attResp)
	}

	// 4. Marks endpoint
	reqMarks := httptest.NewRequest("GET", "/api/my-marks", nil)
	reqMarks.AddCookie(&http.Cookie{Name: "session_token", Value: studentToken})
	rrMarks := httptest.NewRecorder()
	HandleGetMyMarks(rrMarks, reqMarks)
	if rrMarks.Code != http.StatusOK {
		t.Fatalf("expected 200 for my-marks, got %d", rrMarks.Code)
	}

	var marks []models.Mark
	if err := json.NewDecoder(rrMarks.Body).Decode(&marks); err != nil {
		t.Fatalf("failed to decode marks: %v", err)
	}
	if len(marks) != 1 || marks[0].SubjectName != "Chemistry" || marks[0].LetterGrade != "A+" {
		t.Fatalf("unexpected marks: %+v", marks)
	}
}
