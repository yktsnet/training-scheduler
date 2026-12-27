package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"training-scheduler/internal/models"

	"github.com/gin-gonic/gin"
)

// Cleanup for tests (removes temporary JSON files created during the tests)
func cleanupTestJSON(t *testing.T) {
	t.Helper()
	// Remove "internal/database/menu_config.json", which may be created
	// in the current directory (backend/internal/handlers) during the tests
	path := "internal/database/menu_config.json"
	if _, err := os.Stat(path); err == nil {
		os.Remove(path)
		// Remove the parent directory too if it is empty
		os.Remove("internal/database")
		os.Remove("internal")
	}
}

// Guarantee: POST /api/admin/login returns 200 for a password that matches ADMIN_PASSWORD.
// Guarantee: POST /api/admin/login returns a token for a password that matches ADMIN_PASSWORD.
func TestAdminLogin_Success(t *testing.T) {
	db := setupTestDB(t)
	h := &AdminHandler{DB: db}

	router := gin.New()
	router.POST("/api/admin/login", h.Login)

	// Set the ADMIN_PASSWORD environment variable (cleaned up when the test ends)
	origPassword := os.Getenv("ADMIN_PASSWORD")
	os.Setenv("ADMIN_PASSWORD", "testpass123")
	defer func() {
		if origPassword == "" {
			os.Unsetenv("ADMIN_PASSWORD")
		} else {
			os.Setenv("ADMIN_PASSWORD", origPassword)
		}
	}()

	body := `{"password": "testpass123"}`
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/admin/login", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	var resp map[string]string
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp["token"] == "" {
		t.Error("expected token in response, got empty")
	}
}

// Guarantee: POST /api/admin/login returns 401 for a wrong password.
func TestAdminLogin_Failure(t *testing.T) {
	db := setupTestDB(t)
	h := &AdminHandler{DB: db}

	router := gin.New()
	router.POST("/api/admin/login", h.Login)

	// Invalid password
	body := `{"password": "wrongpassword"}`
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/admin/login", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

func TestAdminLogin_DefaultPasswordWhenEnvUnset(t *testing.T) {
	db := setupTestDB(t)
	h := &AdminHandler{DB: db}

	router := gin.New()
	router.POST("/api/admin/login", h.Login)

	origPassword, hadPassword := os.LookupEnv("ADMIN_PASSWORD")
	os.Unsetenv("ADMIN_PASSWORD")
	defer func() {
		if hadPassword {
			os.Setenv("ADMIN_PASSWORD", origPassword)
		}
	}()

	body := `{"password": "admin123"}`
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/admin/login", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200 with default password when ADMIN_PASSWORD unset, got %d: %s", w.Code, w.Body.String())
	}
}

// Guarantee: The admin API returns 401 when the X-Admin-Token header is absent.
// Guarantee: The admin API lets a request through when it has the correct X-Admin-Token.
func TestAdminAuthMiddleware(t *testing.T) {
	router := gin.New()
	router.Use(AdminAuthMiddleware())
	router.GET("/api/admin/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// 1. No header (401)
	w1 := httptest.NewRecorder()
	req1 := httptest.NewRequest(http.MethodGet, "/api/admin/test", nil)
	router.ServeHTTP(w1, req1)
	if w1.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w1.Code)
	}

	// 2. Correct token (200)
	w2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodGet, "/api/admin/test", nil)
	token := getAdminToken()
	req2.Header.Set("X-Admin-Token", token)
	router.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w2.Code)
	}
}

// Guarantee: POST /api/admin/menus saves the menu.
// Guarantee: POST /api/admin/menus returns the menu, with its ID assigned, with 200.
func TestAdminCreateMenu_Success(t *testing.T) {
	defer cleanupTestJSON(t)
	db := setupTestDB(t)
	h := &AdminHandler{DB: db}

	router := gin.New()
	router.POST("/api/admin/menus", h.CreateMenu)

	body := `{"name": "Docker入門", "days": 3, "description": "Dockerの基礎", "url": "https://example.com"}`
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/admin/menus", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	var menu models.Menu
	json.Unmarshal(w.Body.Bytes(), &menu)
	if menu.ID == 0 || menu.Name != "Docker入門" {
		t.Errorf("invalid created menu: %+v", menu)
	}

	// Check that it is saved in the DB
	var count int64
	db.Model(&models.Menu{}).Where("name = ?", "Docker入門").Count(&count)
	if count != 1 {
		t.Error("menu was not saved to DB")
	}
}

// Guarantee: POST /api/admin/menus returns 400 when days is 0 or less.
// Guarantee: POST /api/admin/menus does not save a menu whose days is 0 or less.
func TestAdminCreateMenu_InvalidDays(t *testing.T) {
	defer cleanupTestJSON(t)
	db := setupTestDB(t)
	h := &AdminHandler{DB: db}

	router := gin.New()
	router.POST("/api/admin/menus", h.CreateMenu)

	for _, days := range []int{0, -1} {
		body := fmt.Sprintf(`{"name": "不正メニュー", "days": %d, "description": "desc", "url": "https://example.com"}`, days)
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/admin/menus", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("days=%d: expected 400, got %d: %s", days, w.Code, w.Body.String())
		}
	}

	var count int64
	db.Model(&models.Menu{}).Where("name = ?", "不正メニュー").Count(&count)
	if count != 0 {
		t.Error("menu with invalid days should not be saved to DB")
	}
}

// Guarantee: PUT /api/admin/menus/:id rewrites the menu's name and days.
func TestAdminUpdateMenu_Success(t *testing.T) {
	defer cleanupTestJSON(t)
	db := setupTestDB(t)
	menu := createTestMenu(t, db, "Go基礎", 3)

	h := &AdminHandler{DB: db}
	router := gin.New()
	router.PUT("/api/admin/menus/:id", h.UpdateMenu)

	body := fmt.Sprintf(`{"name": "Go基礎(改)", "days": 4, "description": "Goの応用", "url": "https://example.com"}`)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, fmt.Sprintf("/api/admin/menus/%d", menu.ID), bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	var updated models.Menu
	db.First(&updated, menu.ID)
	if updated.Name != "Go基礎(改)" || updated.Days != 4 {
		t.Errorf("menu was not updated correctly: %+v", updated)
	}
}

// Guarantee: PUT /api/admin/menus/:id returns 400 when days is 0 or less.
// Guarantee: PUT /api/admin/menus/:id does not change the menu on a submission whose days is 0 or less.
func TestAdminUpdateMenu_InvalidDays(t *testing.T) {
	defer cleanupTestJSON(t)
	db := setupTestDB(t)
	menu := createTestMenu(t, db, "Go基礎", 3)

	h := &AdminHandler{DB: db}
	router := gin.New()
	router.PUT("/api/admin/menus/:id", h.UpdateMenu)

	body := `{"name": "Go基礎(改)", "days": 0, "description": "Goの応用", "url": "https://example.com"}`
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, fmt.Sprintf("/api/admin/menus/%d", menu.ID), bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d: %s", w.Code, w.Body.String())
	}

	var unchanged models.Menu
	db.First(&unchanged, menu.ID)
	if unchanged.Name != "Go基礎" || unchanged.Days != 3 {
		t.Errorf("menu should not have been updated: %+v", unchanged)
	}
}

// Guarantee: DELETE /api/admin/menus/:id deletes the menu.
// Guarantee: DELETE /api/admin/menus/:id also deletes that menu's Plan and Progress records.
func TestAdminDeleteMenu_Success(t *testing.T) {
	defer cleanupTestJSON(t)
	db := setupTestDB(t)
	menu := createTestMenu(t, db, "消されるメニュー", 2)
	user := createTestUser(t, db, "🐰")

	// Create related data
	db.Create(&models.Plan{UserID: user.ID, MenuID: menu.ID, Content: "plan"})
	db.Create(&models.Progress{UserID: user.ID, MenuID: menu.ID, OffsetDays: 1})

	h := &AdminHandler{DB: db}
	router := gin.New()
	router.DELETE("/api/admin/menus/:id", h.DeleteMenu)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/api/admin/menus/%d", menu.ID), nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	// Check that it was deleted
	var count int64
	db.Model(&models.Menu{}).Where("id = ?", menu.ID).Count(&count)
	if count != 0 {
		t.Error("menu was not deleted")
	}

	// Check that the related plans and progresses were deleted too
	db.Model(&models.Plan{}).Where("menu_id = ?", menu.ID).Count(&count)
	if count != 0 {
		t.Error("associated plans were not deleted")
	}
	db.Model(&models.Progress{}).Where("menu_id = ?", menu.ID).Count(&count)
	if count != 0 {
		t.Error("associated progresses were not deleted")
	}
}

// Guarantee: The admin API returns 401 for a wrong X-Admin-Token.
func TestAdminAuthMiddleware_WrongToken(t *testing.T) {
	router := gin.New()
	router.Use(AdminAuthMiddleware())
	router.GET("/api/admin/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/admin/test", nil)
	req.Header.Set("X-Admin-Token", "not-a-valid-token")
	router.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

// Guarantee: GET /api/admin/menus returns all registered menus.
func TestAdminGetMenus_ReturnsAll(t *testing.T) {
	db := setupTestDB(t)
	createTestMenu(t, db, "Go基礎", 5)
	createTestMenu(t, db, "Git入門", 3)

	h := &AdminHandler{DB: db}
	router := gin.New()
	router.GET("/api/admin/menus", h.GetMenus)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/admin/menus", nil)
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

// Guarantee: PUT /api/admin/menus/:id returns 404 for a nonexistent ID.
func TestAdminUpdateMenu_NonexistentID_Returns404(t *testing.T) {
	defer cleanupTestJSON(t)
	db := setupTestDB(t)
	h := &AdminHandler{DB: db}
	router := gin.New()
	router.PUT("/api/admin/menus/:id", h.UpdateMenu)

	body := `{"name": "幽霊", "days": 2, "description": "d", "url": "https://example.com"}`
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/api/admin/menus/9999", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d: %s", w.Code, w.Body.String())
	}
}

// Guarantee: DELETE /api/admin/menus/:id returns 404 for a nonexistent ID.
func TestAdminDeleteMenu_NonexistentID_Returns404(t *testing.T) {
	defer cleanupTestJSON(t)
	db := setupTestDB(t)
	h := &AdminHandler{DB: db}
	router := gin.New()
	router.DELETE("/api/admin/menus/:id", h.DeleteMenu)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, "/api/admin/menus/9999", nil)
	router.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d: %s", w.Code, w.Body.String())
	}
}

// From the cwd of the tests (handlers/), the output location resolves to internal/database/menu_config.json
// Guarantee: POST /api/admin/menus writes all menus as they are after saving to menu_config.json.
func TestAdminCreateMenu_WritesMenuConfigJSON(t *testing.T) {
	defer cleanupTestJSON(t)
	db := setupTestDB(t)
	h := &AdminHandler{DB: db}
	router := gin.New()
	router.POST("/api/admin/menus", h.CreateMenu)

	body := `{"name": "書き戻し確認", "days": 2, "description": "d", "url": "https://example.com"}`
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/admin/menus", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	data, err := os.ReadFile("internal/database/menu_config.json")
	if err != nil {
		t.Fatalf("menu_config.json not written: %v", err)
	}
	var menus []models.Menu
	if err := json.Unmarshal(data, &menus); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(menus) != 1 || menus[0].Name != "書き戻し確認" {
		t.Errorf("unexpected menu_config.json content: %+v", menus)
	}
}
