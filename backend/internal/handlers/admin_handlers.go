package handlers

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"training-scheduler/internal/database"
	"training-scheduler/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AdminHandler struct {
	DB *gorm.DB
}

// getAdminToken returns the SHA256 hash of the current ADMIN_PASSWORD (admin123 if not set)
func getAdminToken() string {
	pwd := os.Getenv("ADMIN_PASSWORD")
	if pwd == "" {
		pwd = "admin123"
	}
	hash := sha256.Sum256([]byte(pwd))
	return hex.EncodeToString(hash[:])
}

// AdminAuthMiddleware is middleware that verifies the X-Admin-Token header
func AdminAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("X-Admin-Token")
		expectedToken := getAdminToken()

		if token == "" || token != expectedToken {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized admin access"})
			c.Abort()
			return
		}
		c.Next()
	}
}

// POST /api/admin/login
func (h *AdminHandler) Login(c *gin.Context) {
	var req struct {
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Password is required"})
		return
	}

	pwd := os.Getenv("ADMIN_PASSWORD")
	if pwd == "" {
		pwd = "admin123"
	}

	if req.Password != pwd {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid password"})
		return
	}

	// On successful authentication, return the hashed token
	c.JSON(http.StatusOK, gin.H{
		"token": getAdminToken(),
	})
}

// GET /api/admin/menus (get all menus)
func (h *AdminHandler) GetMenus(c *gin.Context) {
	var menus []models.Menu
	if err := h.DB.Order("id asc").Find(&menus).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, menus)
}

// POST /api/admin/menus (create a new menu)
func (h *AdminHandler) CreateMenu(c *gin.Context) {
	var menu models.Menu
	if err := c.ShouldBindJSON(&menu); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	if menu.Days <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "days must be a positive integer"})
		return
	}

	// Set the ID to zero so that it is numbered automatically as a new record
	menu.ID = 0

	if err := h.DB.Create(&menu).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Write out menu_config.json
	if err := h.rewriteMenuConfigJSON(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to sync JSON: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, menu)
}

// PUT /api/admin/menus/:id (update a menu)
func (h *AdminHandler) UpdateMenu(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid menu ID"})
		return
	}

	var req models.Menu
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	if req.Days <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "days must be a positive integer"})
		return
	}

	req.ID = uint(id)

	var existing models.Menu
	if err := h.DB.First(&existing, req.ID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Menu not found"})
		return
	}

	if err := h.DB.Save(&req).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Write out menu_config.json
	if err := h.rewriteMenuConfigJSON(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to sync JSON: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, req)
}

// DELETE /api/admin/menus/:id (delete a menu and its related data)
func (h *AdminHandler) DeleteMenu(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid menu ID"})
		return
	}

	var existing models.Menu
	if err := h.DB.First(&existing, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Menu not found"})
		return
	}

	err = h.DB.Transaction(func(tx *gorm.DB) error {
		// Delete the related plans
		if err := tx.Where("menu_id = ?", id).Delete(&models.Plan{}).Error; err != nil {
			return err
		}
		// Delete the related progresses
		if err := tx.Where("menu_id = ?", id).Delete(&models.Progress{}).Error; err != nil {
			return err
		}
		// Delete the menu itself
		if err := tx.Delete(&models.Menu{}, id).Error; err != nil {
			return err
		}
		return nil
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Write out menu_config.json
	if err := h.rewriteMenuConfigJSON(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to sync JSON: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "success"})
}

// rewriteMenuConfigJSON writes the latest menu data of the DB to internal/database/menu_config.json
func (h *AdminHandler) rewriteMenuConfigJSON() error {
	var menus []models.Menu
	if err := h.DB.Order("id asc").Find(&menus).Error; err != nil {
		return err
	}

	data, err := json.MarshalIndent(menus, "", "  ")
	if err != nil {
		return err
	}

	externalPath := database.GetMenuConfigPath()
	dir := filepath.Dir(externalPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	return os.WriteFile(externalPath, data, 0644)
}
