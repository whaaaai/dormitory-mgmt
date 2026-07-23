package handlers

import (
	"net/http"
	"strconv"

	"dormitory-mgmt/database"
	"dormitory-mgmt/models"

	"github.com/gin-gonic/gin"
)

func (h *Handler) ListRooms(c *gin.Context) {
	var rooms []models.Room
	query := database.DB.Preload("Building").Order("id desc")

	if buildingID := c.Query("building_id"); buildingID != "" {
		query = query.Where("building_id = ?", buildingID)
	}

	if err := query.Find(&rooms).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询房间失败"})
		return
	}
	c.JSON(http.StatusOK, rooms)
}

func (h *Handler) CreateRoom(c *gin.Context) {
	var room models.Room
	if err := c.ShouldBindJSON(&room); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请填写完整的房间信息"})
		return
	}

	room.Occupied = 0
	if err := database.DB.Create(&room).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "创建房间失败"})
		return
	}

	database.DB.Preload("Building").First(&room, room.ID)
	c.JSON(http.StatusCreated, room)
}

func (h *Handler) UpdateRoom(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的房间ID"})
		return
	}

	var room models.Room
	if err := database.DB.First(&room, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "房间不存在"})
		return
	}

	var input models.Room
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请填写完整的房间信息"})
		return
	}

	if input.Capacity < room.Occupied {
		c.JSON(http.StatusBadRequest, gin.H{"error": "床位总数不能小于已入住人数"})
		return
	}

	room.BuildingID = input.BuildingID
	room.RoomNo = input.RoomNo
	room.Capacity = input.Capacity

	if err := database.DB.Save(&room).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "更新失败"})
		return
	}

	database.DB.Preload("Building").First(&room, room.ID)
	c.JSON(http.StatusOK, room)
}

func (h *Handler) DeleteRoom(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的房间ID"})
		return
	}

	var activeCount int64
	database.DB.Model(&models.Allocation{}).
		Where("room_id = ? AND status = ?", id, "active").
		Count(&activeCount)
	if activeCount > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "该房间仍有在住学生，无法删除"})
		return
	}

	if err := database.DB.Delete(&models.Room{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}
