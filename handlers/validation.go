package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"net/mail"
	"strings"
	"time"
)

const minPasswordLength = 6

// send JSON response
func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Println("writeJSON error:", err)
	}
}

// send error msg with given status
func writeJSONError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{
		"error": message,
	})
}

// plain address with a dot in domain part
func isValidEmail(email string) bool {
	addr, err := mail.ParseAddress(email)
	if err != nil {
		return false
	}

	if addr.Address != email {
		return false
	}
	at := strings.LastIndex(email, "@")
	return strings.Contains(email[at+1:], ".")
}

// date in YYYY-MM-DD format
func isValidDate(dateStr string) bool {
	_, err := time.Parse("2006-01-02", dateStr)
	return err == nil
}

func isNonEmpty(s string) bool {
	return strings.TrimSpace(s) != ""
}

func isUniqueError(err error) bool {
	return err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed")
}

func isForeignKeyError(err error) bool {
	return err != nil && strings.Contains(err.Error(), "FOREIGN KEY constraint failed")
}

// message for a UNIQUE constraint error based on which column failed
func uniqueErrorMessage(err error) string {
	msg := err.Error()
	if strings.Contains(msg, "users.email") {
		return "A user with this email already exists"
	}
	if strings.Contains(msg, "students.class_id") || strings.Contains(msg, "students.roll_number") {
		return "This roll number is already taken in the selected class"
	}
	if strings.Contains(msg, "classes.name") {
		return "A class with this name already exists"
	}
	if strings.Contains(msg, "subjects.code") {
		return "A subject with this code already exists"
	}
	return "A record with this email or unique value already exists"
}

// turn a db error into a clean JSON response.
// constraint errors are the user fault (400) anything else is server fault (500)
func writeDBError(w http.ResponseWriter, err error, fallback string) {
	if isUniqueError(err) {
		writeJSONError(w, http.StatusBadRequest, uniqueErrorMessage(err))
		return
	}
	if isForeignKeyError(err) {
		writeJSONError(w, http.StatusBadRequest, "A related record does not exist or is still in use")
		return
	}
	log.Println(fallback+":", err)
	writeJSONError(w, http.StatusInternalServerError, fallback)
}

// exactly 11 digits
func isValidGuardianPhone(phone string) bool {
	cleaned := strings.TrimSpace(phone)
	if len(cleaned) != 11 {
		return false
	}
	for i := 0; i < len(cleaned); i++ {
		if cleaned[i] < '0' || cleaned[i] > '9' {
			return false
		}
	}
	return true
}
