package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"sms/db"
)

type createNoticeRequest struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

// return all notices newest first
func HandleGetNotices(w http.ResponseWriter, r *http.Request) {
	notices, err := db.GetAllNotices()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load notices")
		return
	}
	writeJSON(w, http.StatusOK, notices)
}

// post a new notice as the logged in user
func HandleCreateNotice(w http.ResponseWriter, r *http.Request) {
	sess, ok := GetSessionFromRequest(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req createNoticeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	title := strings.TrimSpace(req.Title)
	content := strings.TrimSpace(req.Content)
	if title == "" || content == "" {
		writeError(w, http.StatusBadRequest, "title and content are required")
		return
	}

	id, err := db.CreateNotice(title, content, int64(sess.UserID))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create notice")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"id":      id,
		"message": "notice posted",
	})
}

// delete a notice by id
func HandleDeleteNotice(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid notice id")
		return
	}

	if err := db.DeleteNotice(int64(id)); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "notice not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to delete notice")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "notice deleted"})
}
