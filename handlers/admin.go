package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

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

type updateTeacherRequest struct {
	FullName string `json:"full_name"`
	Email    string `json:"email"`
}

type updateStudentRequest struct {
	FullName      string `json:"full_name"`
	Email         string `json:"email"`
	ClassID       int64  `json:"class_id"`
	RollNumber    int64  `json:"roll_number"`
	GuardianPhone string `json:"guardian_phone"`
}

const guardianPhoneError = "Guardian phone number must be exactly 11 digits"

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
		writeJSONError(w, http.StatusInternalServerError, "failed to fetch classes")
		return
	}
	writeJSON(w, http.StatusOK, classes)
}

// create a new class
func HandleCreateClass(w http.ResponseWriter, r *http.Request) {
	var req createClassRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	req.RoomNumber = strings.TrimSpace(req.RoomNumber)
	if !isNonEmpty(req.Name) {
		writeJSONError(w, http.StatusBadRequest, "class name is required")
		return
	}
	if !isNonEmpty(req.RoomNumber) {
		writeJSONError(w, http.StatusBadRequest, "room number is required")
		return
	}

	id, err := db.CreateClass(req.Name, req.RoomNumber)
	if err != nil {
		writeDBError(w, err, "failed to create class")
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
		writeJSONError(w, http.StatusBadRequest, "invalid class id")
		return
	}

	if err := db.DeleteClass(int64(id)); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeJSONError(w, http.StatusNotFound, "class not found")
			return
		}
		if isForeignKeyError(err) {
			writeJSONError(w, http.StatusBadRequest, "cannot delete this class because students are still assigned to it")
			return
		}
		writeDBError(w, err, "failed to delete class")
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
			writeJSONError(w, http.StatusBadRequest, "invalid class_id query parameter")
			return
		}
		classID = int64(parsed)
	}

	subjects, err := db.GetSubjects(classID)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to fetch subjects")
		return
	}
	writeJSON(w, http.StatusOK, subjects)
}

// create a new subject
func HandleCreateSubject(w http.ResponseWriter, r *http.Request) {
	var req createSubjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	req.Code = strings.TrimSpace(req.Code)
	if !isNonEmpty(req.Name) {
		writeJSONError(w, http.StatusBadRequest, "subject name is required")
		return
	}
	if !isNonEmpty(req.Code) {
		writeJSONError(w, http.StatusBadRequest, "subject code is required")
		return
	}
	if req.ClassID <= 0 || req.TeacherID <= 0 {
		writeJSONError(w, http.StatusBadRequest, "please select a class and a teacher")
		return
	}

	id, err := db.CreateSubject(req.Name, req.Code, req.ClassID, req.TeacherID)
	if err != nil {
		if isForeignKeyError(err) {
			writeJSONError(w, http.StatusBadRequest, "selected class or teacher does not exist")
			return
		}
		writeDBError(w, err, "failed to create subject")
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
		writeJSONError(w, http.StatusBadRequest, "invalid subject id")
		return
	}

	if err := db.DeleteSubject(int64(id)); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeJSONError(w, http.StatusNotFound, "subject not found")
			return
		}
		writeDBError(w, err, "failed to delete subject")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "subject deleted"})
}

// return all teachers
func HandleGetTeachers(w http.ResponseWriter, r *http.Request) {
	teachers, err := db.GetAllTeachers()
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to fetch teachers")
		return
	}
	writeJSON(w, http.StatusOK, teachers)
}

// register a new teacher user
func HandleCreateTeacher(w http.ResponseWriter, r *http.Request) {
	var req createTeacherRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.FullName = strings.TrimSpace(req.FullName)
	req.Email = strings.TrimSpace(req.Email)
	if msg := validateAccountFields(req.FullName, req.Email, req.Password); msg != "" {
		writeJSONError(w, http.StatusBadRequest, msg)
		return
	}

	id, err := db.CreateTeacher(req.FullName, req.Email, req.Password)
	if err != nil {
		writeDBError(w, err, "failed to create teacher")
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
			writeJSONError(w, http.StatusBadRequest, "invalid class_id query parameter")
			return
		}
		classID = int64(parsed)
	}

	students, err := db.GetStudents(classID)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to fetch students")
		return
	}
	writeJSON(w, http.StatusOK, students)
}

// register a new student and user account in a transaction
func HandleCreateStudent(w http.ResponseWriter, r *http.Request) {
	var req createStudentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.FullName = strings.TrimSpace(req.FullName)
	req.Email = strings.TrimSpace(req.Email)
	req.GuardianPhone = strings.TrimSpace(req.GuardianPhone)
	if msg := validateAccountFields(req.FullName, req.Email, req.Password); msg != "" {
		writeJSONError(w, http.StatusBadRequest, msg)
		return
	}
	if req.ClassID <= 0 {
		writeJSONError(w, http.StatusBadRequest, "please select a class")
		return
	}
	if req.RollNumber <= 0 {
		writeJSONError(w, http.StatusBadRequest, "roll number must be greater than 0")
		return
	}
	if !isValidGuardianPhone(req.GuardianPhone) {
		writeJSONError(w, http.StatusBadRequest, guardianPhoneError)
		return
	}

	studentID, err := db.CreateStudent(req.FullName, req.Email, req.Password, req.ClassID, req.RollNumber, req.GuardianPhone)
	if err != nil {
		if isForeignKeyError(err) {
			writeJSONError(w, http.StatusBadRequest, "selected class does not exist")
			return
		}
		writeDBError(w, err, "failed to create student")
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

// shared checks for new teacher and student accounts, returns "" if ok
func validateAccountFields(fullName string, email string, password string) string {
	if !isNonEmpty(fullName) {
		return "full name is required"
	}
	if !isNonEmpty(email) {
		return "email is required"
	}
	if !isValidEmail(email) {
		return "please enter a valid email address"
	}
	if !isNonEmpty(password) {
		return "password is required"
	}
	if len(password) < minPasswordLength {
		return "password must be at least 6 characters"
	}
	return ""
}

// return dashboard summary numbers
func HandleGetStats(w http.ResponseWriter, r *http.Request) {
	today := time.Now().Format("2006-01-02")
	stats, err := db.GetDashboardStats(today)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to fetch dashboard stats")
		return
	}
	writeJSON(w, http.StatusOK, stats)
}

// read id from the url
func parseIDParam(w http.ResponseWriter, r *http.Request, name string) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSONError(w, http.StatusBadRequest, "invalid "+name+" id")
		return 0, false
	}
	return id, true
}

// edit a teacher's name and email
func HandleUpdateTeacher(w http.ResponseWriter, r *http.Request) {
	id, ok := parseIDParam(w, r, "teacher")
	if !ok {
		return
	}

	var req updateTeacherRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.FullName = strings.TrimSpace(req.FullName)
	req.Email = strings.TrimSpace(req.Email)
	if !isNonEmpty(req.FullName) {
		writeJSONError(w, http.StatusBadRequest, "full name is required")
		return
	}
	if !isValidEmail(req.Email) {
		writeJSONError(w, http.StatusBadRequest, "please enter a valid email address")
		return
	}

	if err := db.UpdateTeacher(id, req.FullName, req.Email); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeJSONError(w, http.StatusNotFound, "teacher not found")
			return
		}
		writeDBError(w, err, "failed to update teacher")
		return
	}

	writeJSON(w, http.StatusOK, models.User{
		ID:       id,
		FullName: req.FullName,
		Email:    req.Email,
		Role:     "teacher",
	})
}

// delete a teacher who has no subjects left
func HandleDeleteTeacher(w http.ResponseWriter, r *http.Request) {
	id, ok := parseIDParam(w, r, "teacher")
	if !ok {
		return
	}

	if err := db.DeleteTeacher(id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeJSONError(w, http.StatusNotFound, "teacher not found")
			return
		}
		if errors.Is(err, db.ErrTeacherHasSubjects) {
			writeJSONError(w, http.StatusBadRequest, "cannot delete this teacher because they are still assigned to subjects; reassign or delete those subjects first")
			return
		}
		writeDBError(w, err, "failed to delete teacher")
		return
	}

	removeSessionsForUser(id)
	writeJSON(w, http.StatusOK, map[string]string{"message": "teacher deleted"})
}

// edit a student's account and profile
func HandleUpdateStudent(w http.ResponseWriter, r *http.Request) {
	id, ok := parseIDParam(w, r, "student")
	if !ok {
		return
	}

	var req updateStudentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.FullName = strings.TrimSpace(req.FullName)
	req.Email = strings.TrimSpace(req.Email)
	req.GuardianPhone = strings.TrimSpace(req.GuardianPhone)
	if !isNonEmpty(req.FullName) {
		writeJSONError(w, http.StatusBadRequest, "full name is required")
		return
	}
	if !isValidEmail(req.Email) {
		writeJSONError(w, http.StatusBadRequest, "please enter a valid email address")
		return
	}
	if req.ClassID <= 0 {
		writeJSONError(w, http.StatusBadRequest, "please select a class")
		return
	}
	if req.RollNumber <= 0 {
		writeJSONError(w, http.StatusBadRequest, "roll number must be greater than 0")
		return
	}
	if !isValidGuardianPhone(req.GuardianPhone) {
		writeJSONError(w, http.StatusBadRequest, guardianPhoneError)
		return
	}

	err := db.UpdateStudent(id, req.ClassID, req.RollNumber, req.FullName, req.Email, req.GuardianPhone)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeJSONError(w, http.StatusNotFound, "student not found")
			return
		}
		if isForeignKeyError(err) {
			writeJSONError(w, http.StatusBadRequest, "selected class does not exist")
			return
		}
		writeDBError(w, err, "failed to update student")
		return
	}

	writeJSON(w, http.StatusOK, models.Student{
		ID:            id,
		ClassID:       req.ClassID,
		RollNumber:    int(req.RollNumber),
		GuardianPhone: req.GuardianPhone,
		FullName:      req.FullName,
		Email:         req.Email,
	})
}

// delete a student along with their attendance and marks
func HandleDeleteStudent(w http.ResponseWriter, r *http.Request) {
	id, ok := parseIDParam(w, r, "student")
	if !ok {
		return
	}

	// remember the account so its sessions can be closed afterwards
	userID, err := db.GetStudentUserID(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeJSONError(w, http.StatusNotFound, "student not found")
			return
		}
		writeDBError(w, err, "failed to delete student")
		return
	}

	if err := db.DeleteStudent(id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeJSONError(w, http.StatusNotFound, "student not found")
			return
		}
		writeDBError(w, err, "failed to delete student")
		return
	}

	removeSessionsForUser(userID)
	writeJSON(w, http.StatusOK, map[string]string{"message": "student deleted"})
}
