package models

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestUserJSONOmitsPassword(t *testing.T) {
	u := User{
		ID:           1,
		FullName:     "Test Admin",
		Email:        "admin@test.com",
		PasswordHash: "supersecretpasswordhash",
		Role:         "admin",
		CreatedAt:    "2026-11-05 00:00:00",
	}

	data, err := json.Marshal(u)
	if err != nil {
		t.Fatalf("failed to marshal User: %v", err)
	}

	jsonStr := string(data)
	if strings.Contains(jsonStr, "supersecretpasswordhash") || strings.Contains(jsonStr, "password_hash") {
		t.Errorf("User JSON should not contain password hash: %s", jsonStr)
	}
	if !strings.Contains(jsonStr, `"full_name":"Test Admin"`) {
		t.Errorf("expected full_name in JSON: %s", jsonStr)
	}
}
