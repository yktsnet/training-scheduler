package handlers

import (
	"net/http"
	"training-scheduler/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PlansHandler struct {
	DB *gorm.DB
}

// GET /api/plans (get all of the user's plans with menu names)
func (h *PlansHandler) GetPlans(c *gin.Context) {
	userID := c.GetHeader("X-User-Id")
	if userID == "" {
		c.JSON(http.StatusOK, []interface{}{})
		return
	}

	// Struct that matches the dict format of the Python version
	type PlanResponse struct {
		ID       uint   `json:"id"`
		MenuName string `json:"menu_name"`
		Content  string `json:"content"`
	}

	var results []PlanResponse

	// Fetch plans joined with menus (SELECT plans.id, menus.name as menu_name, ...)
	err := h.DB.Table("plans").
		Select("plans.id, menus.name as menu_name, plans.content").
		Joins("join menus on plans.menu_id = menus.id").
		Where("plans.user_id = ?", userID).
		Scan(&results).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, results)
}

// POST /api/plans/:id (update the content of a given plan, for autosave)
func (h *PlansHandler) UpdatePlan(c *gin.Context) {
	userID := c.GetHeader("X-User-Id")
	planID := c.Param("id")

	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var req struct {
		Content string `json:"content"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	// Update the record where both ID and UserID match (protects other users' data)
	result := h.DB.Model(&models.Plan{}).
		Where("id = ? AND user_id = ?", planID, userID).
		Update("content", req.Content)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Plan not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "success"})
}
