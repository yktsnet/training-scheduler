package handlers

import (
	"net/http"
	"strings"
	"training-scheduler/internal/models"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type UsersHandler struct {
	DB *gorm.DB
}

// GET /api/users (get the list of animals)
func (h *UsersHandler) GetUsers(c *gin.Context) {
	var users []models.User
	if err := h.DB.Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, users)
}

// POST /api/users (log in / register with a new animal)
func (h *UsersHandler) CreateUser(c *gin.Context) {
	var req struct {
		Emoji   string `json:"emoji" binding:"required"`
		Initial string `json:"initial"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Emoji is required"})
		return
	}

	initial := strings.TrimSpace(req.Initial)
	initial = strings.ToUpper(initial)
	if initial == "" || utf8.RuneCountInString(initial) > 3 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Initial must be between 1 and 3 characters"})
		return
	}

	// Check whether it is already used
	var existing models.User
	if err := h.DB.Where("emoji = ?", req.Emoji).First(&existing).Error; err == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Already taken"})
		return
	}

	newUser := models.User{
		Emoji:   req.Emoji,
		Initial: initial,
	}
	if err := h.DB.Create(&newUser).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, newUser)
}

// DELETE /api/users/:id (delete the data of an animal)
func (h *UsersHandler) DeleteUser(c *gin.Context) {
	id := c.Param("id")

	err := h.DB.Transaction(func(tx *gorm.DB) error {
		// Delete related data (equivalent to delete().delete() in Flask)
		if err := tx.Where("user_id = ?", id).Delete(&models.Plan{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ?", id).Delete(&models.Report{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ?", id).Delete(&models.Progress{}).Error; err != nil {
			return err
		}
		// Finally delete the user itself
		if err := tx.Delete(&models.User{}, id).Error; err != nil {
			return err
		}
		return nil
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "success"})
}
