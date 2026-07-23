package handlers

import (
	"net/http"
	"strconv"

	"dormitory-mgmt/database"
	"dormitory-mgmt/models"

	"github.com/gin-gonic/gin"
)

func (h *Handler) ListBuildings(c *gin.Context) {
	var buildings []models.Building
	if err := database.DB.Order("id desc").Find(&buildings).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询楼栋失败"})
		return
	}
	c.JSON(http.StatusOK, buildings)
}

func (h *Handler) CreateBuilding(c *gin.Context) {
	var building models.Building
	if err := c.ShouldBindJSON(&building); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请填写完整的楼栋信息"})
		return
	}

	if err := database.DB.Create(&building).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "楼栋名称已存在"})
		return
	}
	c.JSON(http.StatusCreated, building)
}

func (h *Handler) UpdateBuilding(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的楼栋ID"})
		return
	}

	var building models.Building
	if err := database.DB.First(&building, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "楼栋不存在"})
		return
	}

	var input models.Building
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请填写完整的楼栋信息"})
		return
	}

	building.Name = input.Name
	building.Gender = input.Gender
	building.Floors = input.Floors

	if err := database.DB.Save(&building).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "更新失败"})
		return
	}
	c.JSON(http.StatusOK, building)
}

func (h *Handler) DeleteBuilding(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的楼栋ID"})
		return
	}

	var roomCount int64
	database.DB.Model(&models.Room{}).Where("building_id = ?", id).Count(&roomCount)
	if roomCount > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "该楼栋下仍有房间，无法删除"})
		return
	}

	if err := database.DB.Delete(&models.Building{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}
