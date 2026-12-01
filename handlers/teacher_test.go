package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"sms/db"
	"sms/models"
)

func TestAttendanceHandlers(t *testing.T) {
	testDB := setupTestDB(t)
	defer testDB.Close()

	classID, err := db.CreateClass("Grade 10 - A", "101")
	if err != nil {
		t.Fatalf("failed to create class: %v", err)
	}

	s1ID, err := db.CreateStudent("Student One", "s1@school.edu", "pass123", classID, 1, "555-1111")
	if err != nil {
		t.Fatalf("failed to create student 1: %v", err)
	}
	s2ID, err := db.CreateStudent("Student Two", "s2@school.edu", "pass123", classID, 2, "555-2222")
	if err != nil {
		t.Fatalf("failed to create student 2: %v", err)
	}

	// create teacher session
	teacherToken := "teacher-attendance-token"
	sessionMutex.Lock()
	sessions[teacherToken] = Session{
		UserID:    1,
		Role:      "teacher",
		FullName:  "Test Teacher",
		ExpiresAt: time.Now().Add(1 * time.Hour),
	}
	sessionMutex.Unlock()

	// 1. Get unmarked attendance -> returns 2 students with empty status
	reqGet1 := httptest.NewRequest("GET", "/api/attendance?class_id=1&date=2026-12-03", nil)
	rrGet1 := httptest.NewRecorder()
	HandleGetAttendance(rrGet1, reqGet1)
	if rrGet1.Code != http.StatusOK {
		t.Fatalf("expected 200 for get attendance, got %d", rrGet1.Code)
	}

	var recs1 []models.AttendanceRecord
	if err := json.NewDecoder(rrGet1.Body).Decode(&recs1); err != nil {
		t.Fatalf("failed to decode attendance: %v", err)
	}
	if len(recs1) != 2 || recs1[0].Status != "" || recs1[1].Status != "" {
		t.Fatalf("expected 2 unmarked students, got %+v", recs1)
	}

	// 2. Save attendance batch -> 200
	savePayload := models.SaveAttendanceRequest{
		Date: "2026-12-03",
		Records: []models.AttendanceRecord{
			{StudentID: s1ID, Status: "present"},
			{StudentID: s2ID, Status: "absent"},
		},
	}
	bodyBytes, _ := json.Marshal(savePayload)
	reqSave := httptest.NewRequest("POST", "/api/attendance", bytes.NewBuffer(bodyBytes))
	reqSave.AddCookie(&http.Cookie{Name: "session_token", Value: teacherToken})
	rrSave := httptest.NewRecorder()
	HandleSaveAttendance(rrSave, reqSave)
	if rrSave.Code != http.StatusOK {
		t.Fatalf("expected 200 for save attendance, got %d: %s", rrSave.Code, rrSave.Body.String())
	}

	// 3. Upsert attendance batch (change s2 to late) -> 200
	savePayload.Records[1].Status = "late"
	bodyBytes2, _ := json.Marshal(savePayload)
	reqUpsert := httptest.NewRequest("POST", "/api/attendance", bytes.NewBuffer(bodyBytes2))
	reqUpsert.AddCookie(&http.Cookie{Name: "session_token", Value: teacherToken})
	rrUpsert := httptest.NewRecorder()
	HandleSaveAttendance(rrUpsert, reqUpsert)
	if rrUpsert.Code != http.StatusOK {
		t.Fatalf("expected 200 for upsert attendance, got %d", rrUpsert.Code)
	}

	// 4. Get saved attendance -> verify statuses
	reqGet2 := httptest.NewRequest("GET", "/api/attendance?class_id=1&date=2026-12-03", nil)
	rrGet2 := httptest.NewRecorder()
	HandleGetAttendance(rrGet2, reqGet2)
	if rrGet2.Code != http.StatusOK {
		t.Fatalf("expected 200 for get attendance after save, got %d", rrGet2.Code)
	}

	var recs2 []models.AttendanceRecord
	if err := json.NewDecoder(rrGet2.Body).Decode(&recs2); err != nil {
		t.Fatalf("failed to decode saved attendance: %v", err)
	}
	if len(recs2) != 2 || recs2[0].Status != "present" || recs2[1].Status != "late" {
		t.Fatalf("expected present and late, got %+v", recs2)
	}

	// 5. Invalid status -> 400
	invalidPayload := `{"date":"2026-12-03","records":[{"student_id":1,"status":"excused"}]}`
	reqInvalid := httptest.NewRequest("POST", "/api/attendance", bytes.NewBufferString(invalidPayload))
	reqInvalid.AddCookie(&http.Cookie{Name: "session_token", Value: teacherToken})
	rrInvalid := httptest.NewRecorder()
	HandleSaveAttendance(rrInvalid, reqInvalid)
	if rrInvalid.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid status, got %d", rrInvalid.Code)
	}
}

func TestMarksHandlers(t *testing.T) {
	testDB := setupTestDB(t)
	defer testDB.Close()

	classID, err := db.CreateClass("Grade 10 - A", "101")
	if err != nil {
		t.Fatalf("failed to create class: %v", err)
	}
	teacherID, err := db.CreateTeacher("Mr. Smith", "smith@school.edu", "pass123")
	if err != nil {
		t.Fatalf("failed to create teacher: %v", err)
	}
	subjectID, err := db.CreateSubject("Physics", "PHY101", classID, teacherID)
	if err != nil {
		t.Fatalf("failed to create subject: %v", err)
	}
	studentID, err := db.CreateStudent("Student One", "s1@school.edu", "pass123", classID, 1, "555-1111")
	if err != nil {
		t.Fatalf("failed to create student: %v", err)
	}

	// 1. Save midterm mark -> 200 with letter_grade A+
	saveBody, _ := json.Marshal(map[string]any{
		"student_id": studentID,
		"subject_id": subjectID,
		"exam_type":  "midterm",
		"score":      84.5,
	})
	reqSave := httptest.NewRequest("POST", "/api/marks", bytes.NewBuffer(saveBody))
	rrSave := httptest.NewRecorder()
	HandleSaveMark(rrSave, reqSave)
	if rrSave.Code != http.StatusOK {
		t.Fatalf("expected 200 for save mark, got %d: %s", rrSave.Code, rrSave.Body.String())
	}

	var saved models.Mark
	if err := json.NewDecoder(rrSave.Body).Decode(&saved); err != nil {
		t.Fatalf("failed to decode saved mark: %v", err)
	}
	if saved.LetterGrade != "A+" {
		t.Fatalf("expected letter_grade A+, got %s", saved.LetterGrade)
	}

	// 2. Upsert midterm mark to 65.0 (A-) and add final mark 75.0 (A)
	saveBody2, _ := json.Marshal(map[string]any{
		"student_id": studentID,
		"subject_id": subjectID,
		"exam_type":  "midterm",
		"score":      65.0,
	})
	reqUpsert := httptest.NewRequest("POST", "/api/marks", bytes.NewBuffer(saveBody2))
	rrUpsert := httptest.NewRecorder()
	HandleSaveMark(rrUpsert, reqUpsert)
	if rrUpsert.Code != http.StatusOK {
		t.Fatalf("expected 200 for upsert mark, got %d", rrUpsert.Code)
	}

	saveFinal, _ := json.Marshal(map[string]any{
		"student_id": studentID,
		"subject_id": subjectID,
		"exam_type":  "final",
		"score":      75.0,
	})
	reqFinal := httptest.NewRequest("POST", "/api/marks", bytes.NewBuffer(saveFinal))
	rrFinal := httptest.NewRecorder()
	HandleSaveMark(rrFinal, reqFinal)
	if rrFinal.Code != http.StatusOK {
		t.Fatalf("expected 200 for save final mark, got %d", rrFinal.Code)
	}

	// 3. Get marks filtered by exam_type=midterm -> returns 1 mark with A-
	reqGetMid := httptest.NewRequest("GET", "/api/marks?subject_id=1&exam_type=midterm", nil)
	rrGetMid := httptest.NewRecorder()
	HandleGetMarks(rrGetMid, reqGetMid)
	if rrGetMid.Code != http.StatusOK {
		t.Fatalf("expected 200 for get marks, got %d", rrGetMid.Code)
	}

	var marks []models.Mark
	if err := json.NewDecoder(rrGetMid.Body).Decode(&marks); err != nil {
		t.Fatalf("failed to decode marks: %v", err)
	}
	if len(marks) != 1 || marks[0].Score != 65.0 || marks[0].LetterGrade != "A-" || marks[0].StudentName != "Student One" {
		t.Fatalf("unexpected midterm marks: %+v", marks)
	}

	// 4. Invalid score > 100 -> 400
	badScore := `{"student_id":1,"subject_id":1,"exam_type":"final","score":105}`
	reqBadScore := httptest.NewRequest("POST", "/api/marks", bytes.NewBufferString(badScore))
	rrBadScore := httptest.NewRecorder()
	HandleSaveMark(rrBadScore, reqBadScore)
	if rrBadScore.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for score > 100, got %d", rrBadScore.Code)
	}

	// 5. Missing subject_id in GET /api/marks -> 400
	reqNoSub := httptest.NewRequest("GET", "/api/marks", nil)
	rrNoSub := httptest.NewRecorder()
	HandleGetMarks(rrNoSub, reqNoSub)
	if rrNoSub.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing subject_id, got %d", rrNoSub.Code)
	}
}
