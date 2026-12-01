package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"sms/db"
	"sms/models"
)

type createClassRequest struct {
	Name       string `json:"name"`
	RoomNumber string `json:"room_number"`
}

type createSubjectRequest struct {
	Name      string `json:"name"`
	Code      string `json:"code"`
	ClassID   int64  `json:"class_id"`
	TeacherID int64  `json:"teacher_id"`
}

type createTeacherRequest struct {
	FullName string `json:"full_name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type createStudentRequest struct {
	FullName      string `json:"full_name"`
	Email         string `json:"email"`
	Password      string `json:"password"`
	ClassID       int64  `json:"class_id"`
	RollNumber    int    `json:"roll_number"`
	GuardianPhone string `json:"guardian_phone"`
}

// return all classes
func HandleGetClasses(w http.ResponseWriter, r *http.Request) {
	classes, err := db.GetAllClasses()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to fetch classes")
		return
	}
	writeJSON(w, http.StatusOK, classes)
}

// create a new class
func HandleCreateClass(w http.ResponseWriter, r *http.Request) {
	var req createClassRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	req.RoomNumber = strings.TrimSpace(req.RoomNumber)
	if req.Name == "" || req.RoomNumber == "" {
		writeError(w, http.StatusBadRequest, "name and room_number are required")
		return
	}

	id, err := db.CreateClass(req.Name, req.RoomNumber)
	if err != nil {
		writeError(w, http.StatusBadRequest, "failed to create class: "+err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, models.Class{
		ID:         id,
		Name:       req.Name,
		RoomNumber: req.RoomNumber,
	})
}

// delete a class by id
func HandleDeleteClass(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid class id")
		return
	}

	if err := db.DeleteClass(int64(id)); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "class not found")
			return
		}
		writeError(w, http.StatusBadRequest, "failed to delete class: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "class deleted"})
}

// return subjects, optionally filtered by class_id
func HandleGetSubjects(w http.ResponseWriter, r *http.Request) {
	var classID int64
	classIDParam := strings.TrimSpace(r.URL.Query().Get("class_id"))
	if classIDParam != "" {
		parsed, err := strconv.Atoi(classIDParam)
		if err != nil || parsed <= 0 {
			writeError(w, http.StatusBadRequest, "invalid class_id query parameter")
			return
		}
		classID = int64(parsed)
	}

	subjects, err := db.GetSubjects(classID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to fetch subjects")
		return
	}
	writeJSON(w, http.StatusOK, subjects)
}

// create a new subject
func HandleCreateSubject(w http.ResponseWriter, r *http.Request) {
	var req createSubjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	req.Code = strings.TrimSpace(req.Code)
	if req.Name == "" || req.Code == "" || req.ClassID <= 0 || req.TeacherID <= 0 {
		writeError(w, http.StatusBadRequest, "name, code, class_id, and teacher_id are required")
		return
	}

	id, err := db.CreateSubject(req.Name, req.Code, req.ClassID, req.TeacherID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "failed to create subject: "+err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, models.Subject{
		ID:        id,
		Name:      req.Name,
		Code:      req.Code,
		ClassID:   req.ClassID,
		TeacherID: req.TeacherID,
	})
}

// delete a subject by id
func HandleDeleteSubject(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid subject id")
		return
	}

	if err := db.DeleteSubject(int64(id)); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "subject not found")
			return
		}
		writeError(w, http.StatusBadRequest, "failed to delete subject: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "subject deleted"})
}

// return all teachers
func HandleGetTeachers(w http.ResponseWriter, r *http.Request) {
	teachers, err := db.GetAllTeachers()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to fetch teachers")
		return
	}
	writeJSON(w, http.StatusOK, teachers)
}

// register a new teacher user
func HandleCreateTeacher(w http.ResponseWriter, r *http.Request) {
	var req createTeacherRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.FullName = strings.TrimSpace(req.FullName)
	req.Email = strings.TrimSpace(req.Email)
	if req.FullName == "" || req.Email == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "full_name, email, and password are required")
		return
	}

	id, err := db.CreateTeacher(req.FullName, req.Email, req.Password)
	if err != nil {
		writeError(w, http.StatusBadRequest, "failed to create teacher: "+err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, models.User{
		ID:       id,
		FullName: req.FullName,
		Email:    req.Email,
		Role:     "teacher",
	})
}

// return students, optionally filtered by class_id
func HandleGetStudents(w http.ResponseWriter, r *http.Request) {
	var classID int64
	classIDParam := strings.TrimSpace(r.URL.Query().Get("class_id"))
	if classIDParam != "" {
		parsed, err := strconv.Atoi(classIDParam)
		if err != nil || parsed <= 0 {
			writeError(w, http.StatusBadRequest, "invalid class_id query parameter")
			return
		}
		classID = int64(parsed)
	}

	students, err := db.GetStudents(classID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to fetch students")
		return
	}
	writeJSON(w, http.StatusOK, students)
}

// register a new student and user account in a transaction
func HandleCreateStudent(w http.ResponseWriter, r *http.Request) {
	var req createStudentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.FullName = strings.TrimSpace(req.FullName)
	req.Email = strings.TrimSpace(req.Email)
	req.GuardianPhone = strings.TrimSpace(req.GuardianPhone)
	if req.FullName == "" || req.Email == "" || req.Password == "" || req.ClassID <= 0 || req.RollNumber <= 0 {
		writeError(w, http.StatusBadRequest, "full_name, email, password, class_id, and roll_number are required")
		return
	}

	studentID, err := db.CreateStudent(req.FullName, req.Email, req.Password, req.ClassID, req.RollNumber, req.GuardianPhone)
	if err != nil {
		writeError(w, http.StatusBadRequest, "failed to create student: "+err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, models.Student{
		ID:            studentID,
		ClassID:       req.ClassID,
		RollNumber:    req.RollNumber,
		GuardianPhone: req.GuardianPhone,
		FullName:      req.FullName,
		Email:         req.Email,
	})
}
