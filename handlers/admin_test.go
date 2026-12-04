package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"sms/db"
	"sms/models"
)

func TestClassAndSubjectHandlers(t *testing.T) {
	testDB := setupTestDB(t)
	defer testDB.Close()

	// Create class with empty fields -> 400
	reqEmpty := httptest.NewRequest("POST", "/api/classes", bytes.NewBufferString(`{"name":"","room_number":"101"}`))
	rrEmpty := httptest.NewRecorder()
	HandleCreateClass(rrEmpty, reqEmpty)
	if rrEmpty.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for empty class name, got %d", rrEmpty.Code)
	}

	// Create valid class -> 201
	reqCreateClass := httptest.NewRequest("POST", "/api/classes", bytes.NewBufferString(`{"name":"Grade 10 - A","room_number":"204"}`))
	rrCreateClass := httptest.NewRecorder()
	HandleCreateClass(rrCreateClass, reqCreateClass)
	if rrCreateClass.Code != http.StatusCreated {
		t.Fatalf("expected 201 for valid class, got %d: %s", rrCreateClass.Code, rrCreateClass.Body.String())
	}

	var createdClass models.Class
	if err := json.NewDecoder(rrCreateClass.Body).Decode(&createdClass); err != nil {
		t.Fatalf("failed to decode created class: %v", err)
	}
	if createdClass.ID == 0 || createdClass.Name != "Grade 10 - A" {
		t.Fatalf("unexpected created class: %+v", createdClass)
	}

	// Get all classes -> 200
	reqGetClasses := httptest.NewRequest("GET", "/api/classes", nil)
	rrGetClasses := httptest.NewRecorder()
	HandleGetClasses(rrGetClasses, reqGetClasses)
	if rrGetClasses.Code != http.StatusOK {
		t.Fatalf("expected 200 for get classes, got %d", rrGetClasses.Code)
	}

	var classes []models.Class
	if err := json.NewDecoder(rrGetClasses.Body).Decode(&classes); err != nil {
		t.Fatalf("failed to decode classes: %v", err)
	}
	if len(classes) != 1 {
		t.Fatalf("expected 1 class, got %d", len(classes))
	}

	// Insert a teacher user for subject creation
	_, err := db.DB.Exec(`INSERT INTO users (full_name, email, password_hash, role) VALUES (?, ?, ?, ?)`,
		"Jane Teacher", "jane@school.edu", "hash", "teacher")
	if err != nil {
		t.Fatalf("failed to insert teacher: %v", err)
	}

	// Create subject -> 201 (teacher id = 2 since seeded admin is id = 1)
	subjectBody := `{"name":"Mathematics","code":"MATH101","class_id":1,"teacher_id":2}`
	reqCreateSub := httptest.NewRequest("POST", "/api/subjects", bytes.NewBufferString(subjectBody))
	rrCreateSub := httptest.NewRecorder()
	HandleCreateSubject(rrCreateSub, reqCreateSub)
	if rrCreateSub.Code != http.StatusCreated {
		t.Fatalf("expected 201 for create subject, got %d: %s", rrCreateSub.Code, rrCreateSub.Body.String())
	}

	// Get subjects filtered by class_id=1 -> 200 with joined names
	reqGetSub := httptest.NewRequest("GET", "/api/subjects?class_id=1", nil)
	rrGetSub := httptest.NewRecorder()
	HandleGetSubjects(rrGetSub, reqGetSub)
	if rrGetSub.Code != http.StatusOK {
		t.Fatalf("expected 200 for get subjects, got %d", rrGetSub.Code)
	}

	var subjects []models.Subject
	if err := json.NewDecoder(rrGetSub.Body).Decode(&subjects); err != nil {
		t.Fatalf("failed to decode subjects: %v", err)
	}
	if len(subjects) != 1 {
		t.Fatalf("expected 1 subject, got %d", len(subjects))
	}
	if subjects[0].ClassName != "Grade 10 - A" || subjects[0].TeacherName != "Jane Teacher" {
		t.Fatalf("expected joined class and teacher names, got %+v", subjects[0])
	}

	// Delete subject via ServeMux to populate PathValue("id")
	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /api/subjects/{id}", HandleDeleteSubject)
	mux.HandleFunc("DELETE /api/classes/{id}", HandleDeleteClass)

	reqDelSub := httptest.NewRequest("DELETE", "/api/subjects/1", nil)
	rrDelSub := httptest.NewRecorder()
	mux.ServeHTTP(rrDelSub, reqDelSub)
	if rrDelSub.Code != http.StatusOK {
		t.Fatalf("expected 200 for delete subject, got %d", rrDelSub.Code)
	}

	// Delete class -> 200
	reqDelClass := httptest.NewRequest("DELETE", "/api/classes/1", nil)
	rrDelClass := httptest.NewRecorder()
	mux.ServeHTTP(rrDelClass, reqDelClass)
	if rrDelClass.Code != http.StatusOK {
		t.Fatalf("expected 200 for delete class, got %d", rrDelClass.Code)
	}
}

func TestTeacherAndStudentHandlers(t *testing.T) {
	testDB := setupTestDB(t)
	defer testDB.Close()

	// Create a class first for student registration
	classID, err := db.CreateClass("Grade 9 - B", "105")
	if err != nil {
		t.Fatalf("failed to create class: %v", err)
	}

	// Create teacher -> 201
	teacherBody := `{"full_name":"Alice Teacher","email":"alice@school.edu","password":"pass123"}`
	reqCreateTeacher := httptest.NewRequest("POST", "/api/teachers", bytes.NewBufferString(teacherBody))
	rrCreateTeacher := httptest.NewRecorder()
	HandleCreateTeacher(rrCreateTeacher, reqCreateTeacher)
	if rrCreateTeacher.Code != http.StatusCreated {
		t.Fatalf("expected 201 for create teacher, got %d: %s", rrCreateTeacher.Code, rrCreateTeacher.Body.String())
	}

	// Duplicate teacher email -> 400
	reqDupTeacher := httptest.NewRequest("POST", "/api/teachers", bytes.NewBufferString(teacherBody))
	rrDupTeacher := httptest.NewRecorder()
	HandleCreateTeacher(rrDupTeacher, reqDupTeacher)
	if rrDupTeacher.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for duplicate teacher email, got %d", rrDupTeacher.Code)
	}

	// Get teachers -> 200, password_hash omitted
	reqGetTeachers := httptest.NewRequest("GET", "/api/teachers", nil)
	rrGetTeachers := httptest.NewRecorder()
	HandleGetTeachers(rrGetTeachers, reqGetTeachers)
	if rrGetTeachers.Code != http.StatusOK {
		t.Fatalf("expected 200 for get teachers, got %d", rrGetTeachers.Code)
	}
	var teachers []models.User
	if err := json.NewDecoder(rrGetTeachers.Body).Decode(&teachers); err != nil {
		t.Fatalf("failed to decode teachers: %v", err)
	}
	if len(teachers) != 1 || teachers[0].FullName != "Alice Teacher" {
		t.Fatalf("unexpected teachers: %+v", teachers)
	}

	// Create student -> 201
	studentBody := `{"full_name":"Bob Student","email":"bob@school.edu","password":"pass123","class_id":1,"roll_number":10,"guardian_phone":"01711000100"}`
	reqCreateStudent := httptest.NewRequest("POST", "/api/students", bytes.NewBufferString(studentBody))
	rrCreateStudent := httptest.NewRecorder()
	HandleCreateStudent(rrCreateStudent, reqCreateStudent)
	if rrCreateStudent.Code != http.StatusCreated {
		t.Fatalf("expected 201 for create student, got %d: %s", rrCreateStudent.Code, rrCreateStudent.Body.String())
	}

	// Duplicate roll_number in same class -> 400 and transaction rolled back (no orphan user)
	dupRollBody := `{"full_name":"Charlie Student","email":"charlie@school.edu","password":"pass123","class_id":1,"roll_number":10,"guardian_phone":"01711000101"}`
	reqDupRoll := httptest.NewRequest("POST", "/api/students", bytes.NewBufferString(dupRollBody))
	rrDupRoll := httptest.NewRecorder()
	HandleCreateStudent(rrDupRoll, reqDupRoll)
	if rrDupRoll.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for duplicate roll number, got %d", rrDupRoll.Code)
	}

	var orphanCount int
	if err := db.DB.QueryRow("SELECT COUNT(*) FROM users WHERE email = ?", "charlie@school.edu").Scan(&orphanCount); err != nil {
		t.Fatalf("failed to query users: %v", err)
	}
	if orphanCount != 0 {
		t.Fatalf("expected transaction rollback to prevent orphan user, found %d", orphanCount)
	}

	// Get students filtered by class_id -> 200 with joined class_name
	reqGetStudents := httptest.NewRequest("GET", "/api/students?class_id=1", nil)
	rrGetStudents := httptest.NewRecorder()
	HandleGetStudents(rrGetStudents, reqGetStudents)
	if rrGetStudents.Code != http.StatusOK {
		t.Fatalf("expected 200 for get students, got %d", rrGetStudents.Code)
	}
	var students []models.Student
	if err := json.NewDecoder(rrGetStudents.Body).Decode(&students); err != nil {
		t.Fatalf("failed to decode students: %v", err)
	}
	if len(students) != 1 || students[0].ClassID != classID || students[0].ClassName != "Grade 9 - B" || students[0].FullName != "Bob Student" {
		t.Fatalf("unexpected students: %+v", students)
	}
}
