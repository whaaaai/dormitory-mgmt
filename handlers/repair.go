package handlers

import (
	"net/http"
	"strconv"

	"dormitory-mgmt/database"
	"dormitory-mgmt/models"

	"github.com/gin-gonic/gin"
)

func (h *Handler) ListRepairs(c *gin.Context) {
	var repairs []models.Repair
	query := database.DB.Preload("Student").Preload("Room.Building").Order("id desc")

	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Find(&repairs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询报修记录失败"})
		return
	}
	c.JSON(http.StatusOK, repairs)
}

func (h *Handler) CreateRepair(c *gin.Context) {
	var repair models.Repair
	if err := c.ShouldBindJSON(&repair); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请填写完整的报修信息"})
		return
	}

	repair.Status = "pending"
	if err := database.DB.Create(&repair).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "创建报修失败"})
		return
	}

	database.DB.Preload("Student").Preload("Room.Building").First(&repair, repair.ID)
	c.JSON(http.StatusCreated, repair)
}

func (h *Handler) UpdateRepairStatus(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的记录ID"})
		return
	}

	var repair models.Repair
	if err := database.DB.First(&repair, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "记录不存在"})
		return
	}

	var input struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请提供状态"})
		return
	}

	validStatuses := map[string]bool{
		"pending":    true,
		"processing": true,
		"completed":  true,
	}
	if !validStatuses[input.Status] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的状态值"})
		return
	}

	repair.Status = input.Status
	if err := database.DB.Save(&repair).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新失败"})
		return
	}

	database.DB.Preload("Student").Preload("Room.Building").First(&repair, repair.ID)
	c.JSON(http.StatusOK, repair)
}

func (h *Handler) DeleteRepair(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的记录ID"})
		return
	}

	if err := database.DB.Delete(&models.Repair{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}
