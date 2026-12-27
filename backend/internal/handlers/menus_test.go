package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"training-scheduler/internal/models"

	"github.com/gin-gonic/gin"
)

// Guarantee: GET /api/menus returns all registered menus.
func TestGetMenus_ReturnsAll(t *testing.T) {
	db := setupTestDB(t)
	createTestMenu(t, db, "Go基礎", 5)
	createTestMenu(t, db, "Git入門", 3)

	h := &MenusHandler{DB: db}
	router := gin.New()
	router.GET("/api/menus", h.GetMenus)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/menus", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	var menus []models.Menu
	json.Unmarshal(w.Body.Bytes(), &menus)
	if len(menus) != 2 {
		t.Errorf("expected 2 menus, got %d", len(menus))
	}
}

// Guarantee: POST /api/menus/select creates that user's plan for each selected menu.
// Guarantee: The content of a plan created by POST /api/menus/select begins with the line 【メニュー名 研修計画（計N日間）】, where メニュー名 is the menu name and N is the number of days.
// Guarantee: The content of a plan created by POST /api/menus/select has the lines from 1日目： through N日目：.
func TestSaveSelection_CreatesNewPlans(t *testing.T) {
	db := setupTestDB(t)
	user := createTestUser(t, db, "🦅")
	menu := createTestMenu(t, db, "Go基礎", 3)

	h := &MenusHandler{DB: db}
	router := gin.New()
	router.POST("/api/menus/select", h.SaveSelection)

	body := fmt.Sprintf(`{"menu_ids": [%d]}`, menu.ID)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/menus/select", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-Id", fmt.Sprintf("%d", user.ID))
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	var plan models.Plan
	db.Where("user_id = ? AND menu_id = ?", user.ID, menu.ID).First(&plan)
	if plan.ID == 0 {
		t.Fatal("plan was not created")
	}
	// Check the header line
	if !strings.HasPrefix(plan.Content, "【Go基礎 研修計画（計3日間）】") {
		t.Errorf("unexpected header: %q", plan.Content)
	}
	// Check the date template
	if !strings.Contains(plan.Content, "1日目：") || !strings.Contains(plan.Content, "3日目：") {
		t.Errorf("missing day templates: %q", plan.Content)
	}
}

// SaveSelection updates only the first header line of an existing plan and keeps the body
// Guarantee: For an existing plan whose content begins with 【…】, POST /api/menus/select replaces that header with one that has the current menu name and number of days.
// Guarantee: POST /api/menus/select does not change the second and later lines of an existing plan.
func TestSaveSelection_UpdatesHeaderOnly(t *testing.T) {
	db := setupTestDB(t)
	user := createTestUser(t, db, "🦉")
	menu := createTestMenu(t, db, "旧メニュー名", 3)

	// An existing plan with content written by the user
	existingContent := "【旧メニュー名 研修計画（計3日間）】\n1日目：実装完了\n2日目：レビュー中\n3日目："
	db.Create(&models.Plan{UserID: user.ID, MenuID: menu.ID, Content: existingContent})

	// Change the menu name and the number of days
	db.Model(&menu).Updates(models.Menu{Name: "新メニュー名", Days: 4})

	h := &MenusHandler{DB: db}
	router := gin.New()
	router.POST("/api/menus/select", h.SaveSelection)

	body := fmt.Sprintf(`{"menu_ids": [%d]}`, menu.ID)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/menus/select", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-Id", fmt.Sprintf("%d", user.ID))
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	var plan models.Plan
	db.Where("user_id = ? AND menu_id = ?", user.ID, menu.ID).First(&plan)

	if !strings.HasPrefix(plan.Content, "【新メニュー名 研修計画（計4日間）】") {
		t.Errorf("header not updated: %q", plan.Content)
	}
	if !strings.Contains(plan.Content, "1日目：実装完了") {
		t.Errorf("body content was overwritten: %q", plan.Content)
	}
}

// Plans of deselected menus are deleted
// Guarantee: POST /api/menus/select deletes the plans of menus that were not selected.
func TestSaveSelection_DeletesDeselectedPlans(t *testing.T) {
	db := setupTestDB(t)
	user := createTestUser(t, db, "🐬")
	menu1 := createTestMenu(t, db, "Menu1", 2)
	menu2 := createTestMenu(t, db, "Menu2", 2)

	db.Create(&models.Plan{UserID: user.ID, MenuID: menu1.ID, Content: "plan1"})
	db.Create(&models.Plan{UserID: user.ID, MenuID: menu2.ID, Content: "plan2"})

	h := &MenusHandler{DB: db}
	router := gin.New()
	router.POST("/api/menus/select", h.SaveSelection)

	// Select only menu1 -> menu2 is deleted
	body := fmt.Sprintf(`{"menu_ids": [%d]}`, menu1.ID)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/menus/select", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-Id", fmt.Sprintf("%d", user.ID))
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	var count int64
	db.Model(&models.Plan{}).Where("user_id = ? AND menu_id = ?", user.ID, menu2.ID).Count(&count)
	if count != 0 {
		t.Error("deselected plan was not deleted")
	}

	db.Model(&models.Plan{}).Where("user_id = ? AND menu_id = ?", user.ID, menu1.ID).Count(&count)
	if count != 1 {
		t.Error("selected plan should still exist")
	}
}

// Guarantee: POST /api/menus/select ignores a nonexistent menu_id and returns 200.
func TestSaveSelection_NonexistentMenuID_NoOp(t *testing.T) {
	db := setupTestDB(t)
	user := createTestUser(t, db, "🦫")

	h := &MenusHandler{DB: db}
	router := gin.New()
	router.POST("/api/menus/select", h.SaveSelection)

	body := `{"menu_ids": [9999]}`
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/menus/select", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-Id", fmt.Sprintf("%d", user.ID))
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200 (no-op) for nonexistent menu_id, got %d: %s", w.Code, w.Body.String())
	}

	var count int64
	db.Model(&models.Plan{}).Where("user_id = ?", user.ID).Count(&count)
	if count != 0 {
		t.Errorf("expected no plan created for nonexistent menu_id, got %d", count)
	}
}

// Guarantee: POST /api/menus/select returns 401 when the X-User-Id header is absent.
func TestSaveSelection_NoAuth_Returns401(t *testing.T) {
	db := setupTestDB(t)
	h := &MenusHandler{DB: db}
	router := gin.New()
	router.POST("/api/menus/select", h.SaveSelection)

	body := `{"menu_ids": [1]}`
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/menus/select", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}
