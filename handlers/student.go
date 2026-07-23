package handlers

import (
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"dormitory-mgmt/database"
	"dormitory-mgmt/models"

	"github.com/gin-gonic/gin"
)

var (
	studentNoPattern = regexp.MustCompile(`^\d{10}$`)
	phonePattern     = regexp.MustCompile(`^\d{11}$`)
)

func validateStudentInput(student *models.Student) error {
	student.StudentNo = strings.TrimSpace(student.StudentNo)
	student.Name = strings.TrimSpace(student.Name)
	student.Department = strings.TrimSpace(student.Department)
	student.Phone = strings.TrimSpace(student.Phone)

	if student.StudentNo == "" {
		return fmt.Errorf("学号不能为空")
	}
	if !studentNoPattern.MatchString(student.StudentNo) {
		return fmt.Errorf("学号必须是10位数字")
	}
	if student.Name == "" {
		return fmt.Errorf("姓名不能为空")
	}
	if student.Phone == "" {
		return fmt.Errorf("手机号不能为空")
	}
	if !phonePattern.MatchString(student.Phone) {
		return fmt.Errorf("手机号必须是11位数字")
	}
	return nil
}

func (h *Handler) ListStudents(c *gin.Context) {
	var students []models.Student
	query := database.DB.Order("id desc")

	if keyword := c.Query("keyword"); keyword != "" {
		like := "%" + keyword + "%"
		query = query.Where("name LIKE ? OR student_no LIKE ? OR department LIKE ?", like, like, like)
	}

	if err := query.Find(&students).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询学生失败"})
		return
	}
	c.JSON(http.StatusOK, students)
}

func (h *Handler) GetStudent(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的学生ID"})
		return
	}

	var student models.Student
	if err := database.DB.First(&student, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "学生不存在"})
		return
	}
	c.JSON(http.StatusOK, student)
}

func (h *Handler) CreateStudent(c *gin.Context) {
	var student models.Student
	if err := c.ShouldBindJSON(&student); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请填写完整的学生信息"})
		return
	}

	if err := validateStudentInput(&student); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := database.DB.Create(&student).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "学号已存在或数据无效"})
		return
	}
	c.JSON(http.StatusCreated, student)
}

func (h *Handler) UpdateStudent(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的学生ID"})
		return
	}

	var student models.Student
	if err := database.DB.First(&student, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "学生不存在"})
		return
	}

	var input models.Student
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请填写完整的学生信息"})
		return
	}

	if err := validateStudentInput(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	student.StudentNo = input.StudentNo
	student.Name = input.Name
	student.Gender = input.Gender
	student.Department = input.Department
	student.Phone = input.Phone

	if err := database.DB.Save(&student).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "更新失败，学号可能重复"})
		return
	}
	c.JSON(http.StatusOK, student)
}

func (h *Handler) DeleteStudent(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的学生ID"})
		return
	}

	var activeCount int64
	database.DB.Model(&models.Allocation{}).
		Where("student_id = ? AND status = ?", id, "active").
		Count(&activeCount)
	if activeCount > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "该学生仍有在住记录，无法删除"})
		return
	}

	if err := database.DB.Delete(&models.Student{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}
