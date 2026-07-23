package handlers

import (
	"net/http"
	"time"

	"dormitory-mgmt/config"
	"dormitory-mgmt/database"
	"dormitory-mgmt/middleware"
	"dormitory-mgmt/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type Handler struct {
	cfg *config.Config
}

func New(cfg *config.Config) *Handler {
	return &Handler{cfg: cfg}
}

type loginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (h *Handler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "用户名和密码不能为空"})
		return
	}

	var user models.User
	if err := database.DB.Where("username = ?", req.Username).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "用户名或密码错误"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "用户名或密码错误"})
		return
	}

	claims := middleware.Claims{
		UserID:   user.ID,
		Username: user.Username,
		Role:     user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenStr, err := token.SignedString([]byte(h.cfg.JWTSecret))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "生成令牌失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token": tokenStr,
		"user": gin.H{
			"id":       user.ID,
			"username": user.Username,
			"role":     user.Role,
		},
	})
}

func (h *Handler) Dashboard(c *gin.Context) {
	var stats models.DashboardStats

	database.DB.Model(&models.Student{}).Count(&stats.StudentCount)
	database.DB.Model(&models.Building{}).Count(&stats.BuildingCount)
	database.DB.Model(&models.Room{}).Count(&stats.RoomCount)
	database.DB.Model(&models.Repair{}).Where("status = ?", "pending").Count(&stats.PendingRepairs)

	var rooms []models.Room
	database.DB.Find(&rooms)
	for _, room := range rooms {
		stats.OccupiedBeds += int64(room.Occupied)
		stats.AvailableBeds += int64(room.Capacity - room.Occupied)
	}

	c.JSON(http.StatusOK, stats)
}
