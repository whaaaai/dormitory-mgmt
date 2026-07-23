package handlers

import (
	"net/http"
	"strconv"
	"time"

	"dormitory-mgmt/database"
	"dormitory-mgmt/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type allocationRequest struct {
	StudentID uint      `json:"student_id" binding:"required"`
	RoomID    uint      `json:"room_id" binding:"required"`
	BedNo     int       `json:"bed_no" binding:"required"`
	CheckIn   time.Time `json:"check_in" binding:"required"`
}

func (h *Handler) ListAllocations(c *gin.Context) {
	var allocations []models.Allocation
	query := database.DB.Preload("Student").Preload("Room.Building").Order("id desc")

	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Find(&allocations).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询住宿记录失败"})
		return
	}
	c.JSON(http.StatusOK, allocations)
}

func (h *Handler) CreateAllocation(c *gin.Context) {
	var req allocationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请填写完整的入住信息"})
		return
	}

	var student models.Student
	if err := database.DB.First(&student, req.StudentID).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "学生不存在"})
		return
	}

	var activeCount int64
	database.DB.Model(&models.Allocation{}).
		Where("student_id = ? AND status = ?", req.StudentID, "active").
		Count(&activeCount)
	if activeCount > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "该学生已有在住记录"})
		return
	}

	var allocation models.Allocation
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		var room models.Room
		if err := tx.First(&room, req.RoomID).Error; err != nil {
			return err
		}

		if room.Occupied >= room.Capacity {
			return gorm.ErrInvalidData
		}

		if req.BedNo < 1 || req.BedNo > room.Capacity {
			return gorm.ErrInvalidData
		}

		var bedCount int64
		tx.Model(&models.Allocation{}).
			Where("room_id = ? AND bed_no = ? AND status = ?", req.RoomID, req.BedNo, "active").
			Count(&bedCount)
		if bedCount > 0 {
			return gorm.ErrDuplicatedKey
		}

		allocation = models.Allocation{
			StudentID: req.StudentID,
			RoomID:    req.RoomID,
			BedNo:     req.BedNo,
			CheckIn:   req.CheckIn,
			Status:    "active",
		}
		if err := tx.Create(&allocation).Error; err != nil {
			return err
		}

		return tx.Model(&room).Update("occupied", room.Occupied+1).Error
	})

	if err != nil {
		switch err {
		case gorm.ErrInvalidData:
			c.JSON(http.StatusBadRequest, gin.H{"error": "房间已满或床位号无效"})
		case gorm.ErrDuplicatedKey:
			c.JSON(http.StatusBadRequest, gin.H{"error": "该床位已被占用"})
		default:
			c.JSON(http.StatusBadRequest, gin.H{"error": "入住登记失败"})
		}
		return
	}

	database.DB.Preload("Student").Preload("Room.Building").First(&allocation, allocation.ID)
	c.JSON(http.StatusCreated, allocation)
}

func (h *Handler) CheckoutAllocation(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的记录ID"})
		return
	}

	var allocation models.Allocation
	if err := database.DB.First(&allocation, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "记录不存在"})
		return
	}

	if allocation.Status != "active" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "该记录已退房"})
		return
	}

	now := time.Now()
	err = database.DB.Transaction(func(tx *gorm.DB) error {
		allocation.Status = "checked_out"
		allocation.CheckOut = &now
		if err := tx.Save(&allocation).Error; err != nil {
			return err
		}

		var room models.Room
		if err := tx.First(&room, allocation.RoomID).Error; err != nil {
			return err
		}

		newOccupied := room.Occupied - 1
		if newOccupied < 0 {
			newOccupied = 0
		}
		return tx.Model(&room).Update("occupied", newOccupied).Error
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "退房失败"})
		return
	}

	database.DB.Preload("Student").Preload("Room.Building").First(&allocation, allocation.ID)
	c.JSON(http.StatusOK, allocation)
}
