package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestIsValidEmail(t *testing.T) {
	valid := []string{
		"admin@school.edu",
		"sadia.afrin@school.edu",
		"student+1@mail.example.com",
	}
	for _, email := range valid {
		if !isValidEmail(email) {
			t.Errorf("expected %q to be valid", email)
		}
	}

	invalid := []string{
		"",
		"   ",
		"plainaddress",
		"missing-at.com",
		"user@nodot",
		"@school.edu",
		"user@",
		"Jane <jane@school.edu>",
		"user name@school.edu",
	}
	for _, email := range invalid {
		if isValidEmail(email) {
			t.Errorf("expected %q to be invalid", email)
		}
	}
}

func TestIsValidDate(t *testing.T) {
	valid := []string{"2026-12-06", "2024-02-29", "2000-01-01"}
	for _, d := range valid {
		if !isValidDate(d) {
			t.Errorf("expected %q to be valid", d)
		}
	}

	invalid := []string{"", "2026-13-01", "2026-02-30", "06-12-2026", "2026/12/06", "2026-1-6", "today"}
	for _, d := range invalid {
		if isValidDate(d) {
			t.Errorf("expected %q to be invalid", d)
		}
	}
}

func TestIsNonEmpty(t *testing.T) {
	if isNonEmpty("") || isNonEmpty("   ") || isNonEmpty("\t\n") {
		t.Error("expected blank strings to be empty")
	}
	if !isNonEmpty(" a ") {
		t.Error("expected ' a ' to be non-empty")
	}
}

// helper to read {"error": "..."} from a response
func readErrorMessage(t *testing.T, rr *httptest.ResponseRecorder) string {
	if ct := rr.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("expected Content-Type application/json, got %q", ct)
	}
	var body map[string]string
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatalf("response is not JSON: %v (%s)", err, rr.Body.String())
	}
	return body["error"]
}

func TestSaveMarkInvalidScore(t *testing.T) {
	setupTestDB(t)

	bodies := []string{
		`{"student_id":1,"subject_id":1,"exam_type":"midterm","score":150}`,
		`{"student_id":1,"subject_id":1,"exam_type":"midterm","score":-5}`,
		`{"student_id":1,"subject_id":1,"exam_type":"quiz","score":50}`,
	}
	for _, b := range bodies {
		req := httptest.NewRequest("POST", "/api/marks", bytes.NewBufferString(b))
		rr := httptest.NewRecorder()
		HandleSaveMark(rr, req)

		if rr.Code != http.StatusBadRequest {
			t.Errorf("body %s: expected 400, got %d", b, rr.Code)
			continue
		}
		if msg := readErrorMessage(t, rr); msg == "" {
			t.Errorf("body %s: expected an error message", b)
		}
	}
}

func TestCreateTeacherValidationAndDuplicate(t *testing.T) {
	setupTestDB(t)

	// bad input -> 400 before touching the db
	badBodies := []string{
		`{"full_name":"   ","email":"a@school.edu","password":"pass123"}`,
		`{"full_name":"Ann","email":"not-an-email","password":"pass123"}`,
		`{"full_name":"Ann","email":"a@school.edu","password":"123"}`,
		`{"full_name":"Ann","email":"a@school.edu","password":"      "}`,
	}
	for _, b := range badBodies {
		req := httptest.NewRequest("POST", "/api/teachers", bytes.NewBufferString(b))
		rr := httptest.NewRecorder()
		HandleCreateTeacher(rr, req)
		if rr.Code != http.StatusBadRequest {
			t.Errorf("body %s: expected 400, got %d", b, rr.Code)
		}
	}

	// whitespace gets trimmed before saving
	good := `{"full_name":"  Ann Teacher  ","email":"  ann@school.edu ","password":"pass123"}`
	req := httptest.NewRequest("POST", "/api/teachers", bytes.NewBufferString(good))
	rr := httptest.NewRecorder()
	HandleCreateTeacher(rr, req)
	if rr.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rr.Code, rr.Body.String())
	}
	var created map[string]any
	json.Unmarshal(rr.Body.Bytes(), &created)
	if created["full_name"] != "Ann Teacher" || created["email"] != "ann@school.edu" {
		t.Errorf("expected trimmed name and email, got %v", created)
	}

	// same email again -> friendly 400, not a raw sqlite error
	req = httptest.NewRequest("POST", "/api/teachers", bytes.NewBufferString(good))
	rr = httptest.NewRecorder()
	HandleCreateTeacher(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for duplicate email, got %d", rr.Code)
	}
	if msg := readErrorMessage(t, rr); msg != "A user with this email already exists" {
		t.Errorf("unexpected duplicate email message: %q", msg)
	}
}

func TestIsValidGuardianPhone(t *testing.T) {
	valid := []string{"01712345678", "00000000000", "  01712345678  "}
	for _, p := range valid {
		if !isValidGuardianPhone(p) {
			t.Errorf("expected %q to be valid", p)
		}
	}

	invalid := []string{
		"",
		"           ",
		"0171234567",   
		"017123456789", 
		"0171234567a",
		"01712-45678",
		"+8801712345",
		"0171234 678",
		"০১৭১২৩৪৫৬৭৮", 
	}
	for _, p := range invalid {
		if isValidGuardianPhone(p) {
			t.Errorf("expected %q to be invalid", p)
		}
	}
}
