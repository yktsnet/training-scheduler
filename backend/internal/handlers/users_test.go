package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"training-scheduler/internal/models"

	"github.com/gin-gonic/gin"
)

// Guarantee: GET /api/users returns an empty array with 200 when there are no users at all.
func TestGetUsers_Empty(t *testing.T) {
	db := setupTestDB(t)
	h := &UsersHandler{DB: db}
	router := gin.New()
	router.GET("/api/users", h.GetUsers)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/users", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	var result []models.User
	json.Unmarshal(w.Body.Bytes(), &result)
	if len(result) != 0 {
		t.Errorf("expected empty list, got %d items", len(result))
	}
}

// Guarantee: POST /api/users creates a user from emoji and initial.
// Guarantee: POST /api/users returns the created user with 200.
// Guarantee: POST /api/users saves initial in uppercase.
// Guarantee: POST /api/users gives the created user a nonzero ID.
func TestCreateUser_Success(t *testing.T) {
	db := setupTestDB(t)
	h := &UsersHandler{DB: db}
	router := gin.New()
	router.POST("/api/users", h.CreateUser)

	body := `{"emoji": "🦁", "initial": "yt"}`
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/users", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var result models.User
	json.Unmarshal(w.Body.Bytes(), &result)
	if result.Emoji != "🦁" {
		t.Errorf("expected emoji 🦁, got %s", result.Emoji)
	}
	if result.Initial != "YT" {
		t.Errorf("expected initial YT (uppercased), got %s", result.Initial)
	}
	if result.ID == 0 {
		t.Error("expected non-zero ID")
	}
}

// Guarantee: POST /api/users returns 400 when the same emoji is already registered.
func TestCreateUser_DuplicateEmoji(t *testing.T) {
	db := setupTestDB(t)
	h := &UsersHandler{DB: db}
	router := gin.New()
	router.POST("/api/users", h.CreateUser)

	body := `{"emoji": "🐰", "initial": "BB"}`

	// 1st time: success
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/users", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("first create failed: %s", w.Body.String())
	}

	// 2nd time: duplicate error
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/users", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for duplicate, got %d", w.Code)
	}
}

// Guarantee: POST /api/users returns 400 when initial is an empty string or only whitespace.
// Guarantee: POST /api/users returns 400 when initial is 4 or more characters.
// Guarantee: POST /api/users accepts a 3-character initial.
func TestCreateUser_InitialValidation(t *testing.T) {
	db := setupTestDB(t)
	h := &UsersHandler{DB: db}
	router := gin.New()
	router.POST("/api/users", h.CreateUser)

	tests := []struct {
		name       string
		body       string
		expectedCode int
	}{
		{
			name:       "empty initial",
			body:       `{"emoji": "🦊", "initial": ""}`,
			expectedCode: http.StatusBadRequest,
		},
		{
			name:       "too long initial",
			body:       `{"emoji": "🦊", "initial": "ABCD"}`,
			expectedCode: http.StatusBadRequest,
		},
		{
			name:       "whitespace initial",
			body:       `{"emoji": "🦊", "initial": "   "}`,
			expectedCode: http.StatusBadRequest,
		},
		{
			name:       "valid 3 chars",
			body:       `{"emoji": "🦊", "initial": "abc"}`,
			expectedCode: http.StatusOK,
		},
		{
			name:       "valid 3 multibyte chars",
			body:       `{"emoji": "🐻", "initial": "あいう"}`,
			expectedCode: http.StatusOK,
		},
		{
			name:       "too long multibyte initial",
			body:       `{"emoji": "🐯", "initial": "あいうえ"}`,
			expectedCode: http.StatusBadRequest,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/api/users", bytes.NewBufferString(tc.body))
			req.Header.Set("Content-Type", "application/json")
			router.ServeHTTP(w, req)
			if w.Code != tc.expectedCode {
				t.Errorf("expected %d, got %d: %s", tc.expectedCode, w.Code, w.Body.String())
			}
		})
	}
}

// Guarantee: POST /api/users returns 400 when emoji is absent.
func TestCreateUser_EmojiRequired(t *testing.T) {
	db := setupTestDB(t)
	h := &UsersHandler{DB: db}
	router := gin.New()
	router.POST("/api/users", h.CreateUser)

	body := `{"initial": "yt"}`
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/users", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for missing emoji, got %d: %s", w.Code, w.Body.String())
	}
}

// Guarantee: DELETE /api/users/:id returns 200 even for a nonexistent ID.
func TestDeleteUser_NonexistentID_NoOp(t *testing.T) {
	db := setupTestDB(t)
	h := &UsersHandler{DB: db}
	router := gin.New()
	router.DELETE("/api/users/:id", h.DeleteUser)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, "/api/users/9999", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200 (no-op) for nonexistent user, got %d: %s", w.Code, w.Body.String())
	}
}

// Guarantee: DELETE /api/users/:id also deletes that user's Plan, Report and Progress records.
func TestDeleteUser_CascadesRelatedData(t *testing.T) {
	db := setupTestDB(t)
	user := createTestUser(t, db, "🐻")
	menu := createTestMenu(t, db, "Test Menu", 3)

	db.Create(&models.Plan{UserID: user.ID, MenuID: menu.ID, Content: "test plan"})
	db.Create(&models.Report{UserID: user.ID, Date: "2025-01-01", Content: "test report"})
	db.Create(&models.Progress{UserID: user.ID, MenuID: menu.ID})

	h := &UsersHandler{DB: db}
	router := gin.New()
	router.DELETE("/api/users/:id", h.DeleteUser)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/api/users/%d", user.ID), nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	var planCount, reportCount, progressCount int64
	db.Model(&models.Plan{}).Where("user_id = ?", user.ID).Count(&planCount)
	db.Model(&models.Report{}).Where("user_id = ?", user.ID).Count(&reportCount)
	db.Model(&models.Progress{}).Where("user_id = ?", user.ID).Count(&progressCount)

	if planCount != 0 {
		t.Errorf("plans not deleted: got %d", planCount)
	}
	if reportCount != 0 {
		t.Errorf("reports not deleted: got %d", reportCount)
	}
	if progressCount != 0 {
		t.Errorf("progress not deleted: got %d", progressCount)
	}
}
