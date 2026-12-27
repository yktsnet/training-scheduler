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

// Guarantee: GET /api/overview sets target_days of a menu that has no Progress to the menu's number of days.
func TestGetOverview_FallsBackToMenuDays(t *testing.T) {
	db := setupTestDB(t)
	user := createTestUser(t, db, "🦁")
	menu := createTestMenu(t, db, "Vue入門", 7)
	db.Create(&models.Plan{UserID: user.ID, MenuID: menu.ID, Content: "計画"})
	// No Progress is created -> TargetDays falls back to Menu.Days

	h := &OverviewHandler{DB: db}
	router := gin.New()
	router.GET("/api/overview", h.GetOverview)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/overview", nil)
	req.Header.Set("X-User-Id", fmt.Sprintf("%d", user.ID))
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var items []struct {
		MenuName   string `json:"menu_name"`
		TargetDays int    `json:"target_days"`
	}
	json.Unmarshal(w.Body.Bytes(), &items)
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	if items[0].TargetDays != 7 {
		t.Errorf("expected target_days to fall back to menu days 7, got %d", items[0].TargetDays)
	}
}

// Guarantee: GET /api/overview sets target_days of a menu that has a Progress to the Progress value.
func TestGetOverview_UsesProgressTargetDaysWhenPresent(t *testing.T) {
	db := setupTestDB(t)
	user := createTestUser(t, db, "🦔")
	menu := createTestMenu(t, db, "React入門", 7)
	db.Create(&models.Plan{UserID: user.ID, MenuID: menu.ID, Content: "計画"})
	db.Create(&models.Progress{UserID: user.ID, MenuID: menu.ID, TargetDays: 10})

	h := &OverviewHandler{DB: db}
	router := gin.New()
	router.GET("/api/overview", h.GetOverview)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/overview", nil)
	req.Header.Set("X-User-Id", fmt.Sprintf("%d", user.ID))
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var items []struct {
		TargetDays int `json:"target_days"`
	}
	json.Unmarshal(w.Body.Bytes(), &items)
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	if items[0].TargetDays != 10 {
		t.Errorf("expected target_days to use Progress value 10, got %d", items[0].TargetDays)
	}
}

// Guarantee: On a second submission for the same user and the same menu, POST /api/overview rewrites offset_days without adding a row.
func TestUpdateOverview_UpsertsProgress(t *testing.T) {
	db := setupTestDB(t)
	user := createTestUser(t, db, "🐨")
	menu := createTestMenu(t, db, "テスト設計", 4)

	h := &OverviewHandler{DB: db}
	router := gin.New()
	router.POST("/api/overview", h.UpdateOverview)

	send := func(offset float64) {
		body := fmt.Sprintf(`{"menu_id": %d, "offset_days": %v, "status_memo": "順調"}`, menu.ID, offset)
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/overview", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-User-Id", fmt.Sprintf("%d", user.ID))
		router.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
		}
	}

	send(1.0)
	send(3.0) // the same user+menu is upserted and not duplicated

	var rows []models.Progress
	db.Where("user_id = ? AND menu_id = ?", user.ID, menu.ID).Find(&rows)
	if len(rows) != 1 {
		t.Fatalf("expected 1 progress row (upsert), got %d", len(rows))
	}
	if rows[0].OffsetDays != 3.0 {
		t.Errorf("expected offset_days 3.0, got %v", rows[0].OffsetDays)
	}
}

// Guarantee: On a second submission for the same user and the same menu, POST /api/overview rewrites offset_days without adding a row.
func TestUpdateOverview_StoresZeroValuesAndKeepsOmittedFields(t *testing.T) {
	db := setupTestDB(t)
	user := createTestUser(t, db, "🐼")
	other := createTestUser(t, db, "🐸")
	menu := createTestMenu(t, db, "Go入門", 5)
	db.Create(&models.Progress{UserID: other.ID, MenuID: menu.ID, StatusMemo: "他の人"})

	h := &OverviewHandler{DB: db}
	router := gin.New()
	router.POST("/api/overview", h.UpdateOverview)

	send := func(fields string) {
		body := fmt.Sprintf(`{"menu_id": %d, %s}`, menu.ID, fields)
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/overview", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-User-Id", fmt.Sprintf("%d", user.ID))
		router.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
		}
	}

	send(`"start_date": "2026-01-05", "target_days": 9, "offset_days": 3, "status_memo": "順調", "is_completed": true`)
	// id and user_id in the body must not redirect the update to another row
	send(`"id": 1, "user_id": 2, "offset_days": 0, "status_memo": "", "is_completed": false`)

	var rows []models.Progress
	db.Where("user_id = ? AND menu_id = ?", user.ID, menu.ID).Find(&rows)
	if len(rows) != 1 {
		t.Fatalf("expected 1 progress row, got %d", len(rows))
	}
	got := rows[0]
	if got.OffsetDays != 0 || got.StatusMemo != "" || got.IsCompleted {
		t.Errorf("expected zero values to be stored, got %+v", got)
	}
	if got.StartDate != "2026-01-05" || got.TargetDays != 9 {
		t.Errorf("expected omitted fields to be kept, got %+v", got)
	}
	var untouched models.Progress
	db.Where("user_id = ?", other.ID).First(&untouched)
	if untouched.StatusMemo != "他の人" {
		t.Errorf("expected another user's progress to be untouched, got %+v", untouched)
	}
}

// Guarantee: POST /api/overview returns 401 when the X-User-Id header is absent.
func TestUpdateOverview_NoAuth_Returns401(t *testing.T) {
	db := setupTestDB(t)
	h := &OverviewHandler{DB: db}
	router := gin.New()
	router.POST("/api/overview", h.UpdateOverview)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/overview", bytes.NewBufferString(`{"menu_id":1}`))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

// Guarantee: GET /api/overview returns an empty array with 200 when the X-User-Id header is absent.
func TestGetOverview_NoAuth_ReturnsEmpty(t *testing.T) {
	db := setupTestDB(t)
	h := &OverviewHandler{DB: db}
	router := gin.New()
	router.GET("/api/overview", h.GetOverview)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/overview", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	var result []interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || len(result) != 0 {
		t.Errorf("expected empty array without auth, got %s", w.Body.String())
	}
}
