package controllers

import (
	"backend-tcl/config"
	"backend-tcl/helpers"
	"backend-tcl/models"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type TaskInput struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
	Status      string `json:"status" binding:"required,oneof=Done Pending"`
}

func GetTasks(c *gin.Context) {
	var tasks []models.Task

	userID := c.GetFloat64("user_id")
	page := 1
	limit := 10
	search := strings.TrimSpace(c.Query("search"))

	if pageParam := c.Query("page"); pageParam != "" {
		parsedPage, err := strconv.Atoi(pageParam)
		if err != nil || parsedPage < 1 {
			helpers.BadRequest(c, "Parameter page tidak valid", nil)
			return
		}
		page = parsedPage
	}

	if limitParam := c.Query("limit"); limitParam != "" {
		parsedLimit, err := strconv.Atoi(limitParam)
		if err != nil || parsedLimit < 1 {
			helpers.BadRequest(c, "Parameter limit tidak valid", nil)
			return
		}
		limit = parsedLimit
	}

	query := config.DB.Model(&models.Task{}).
		Where("user_id = ?", uint(userID))

	if search != "" {
		searchPattern := "%" + search + "%"
		query = query.Where(
			"title LIKE ? OR description LIKE ? OR status LIKE ?",
			searchPattern,
			searchPattern,
			searchPattern,
		)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		helpers.ServerError(c, "Gagal menghitung data task", gin.H{
			"error": err.Error(),
		})
		return
	}

	// Menghitung total_page
	// Menggunakan tipe int64 untuk limit agar sesuai dengan tipe total
	totalPage := int((total + int64(limit) - 1) / int64(limit))

	offset := (page - 1) * limit

	if err := query.
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&tasks).Error; err != nil {
		helpers.ServerError(c, "Gagal mengambil data task", gin.H{
			"error": err.Error(),
		})
		return
	}

	helpers.Success(c, "Berhasil mengambil data task", gin.H{
		"tasks": tasks,
		"pagination": gin.H{
			"page":       page,
			"limit":      limit,
			"total":      total,
			"total_page": totalPage, // Field total_page ditambahkan di sini
		},
		"search": search,
	})
}

func GetTaskByID(c *gin.Context) {
	id := c.Param("id")
	userID := c.GetFloat64("user_id")

	var task models.Task

	if err := config.DB.
		Where("id = ? AND user_id = ?", id, uint(userID)).
		First(&task).Error; err != nil {
		helpers.NotFound(c, "Task tidak ditemukan", nil)
		return
	}

	helpers.Success(c, "Berhasil mengambil detail task", task)
}

func CreateTask(c *gin.Context) {
	var input TaskInput

	if err := c.ShouldBindJSON(&input); err != nil {
		helpers.BadRequest(c, "Data tidak valid", gin.H{
			"error": err.Error(),
		})
		return
	}

	userID := c.GetFloat64("user_id")

	task := models.Task{
		UserID:      uint(userID),
		Title:       input.Title,
		Description: input.Description,
		Status:      input.Status,
	}

	if err := config.DB.Create(&task).Error; err != nil {
		helpers.ServerError(c, "Gagal membuat task", gin.H{
			"error": err.Error(),
		})
		return
	}

	helpers.Created(c, "Task berhasil dibuat", task)
}

func UpdateTask(c *gin.Context) {
	id := c.Param("id")
	userID := c.GetFloat64("user_id")

	var task models.Task

	if err := config.DB.
		Where("id = ? AND user_id = ?", id, uint(userID)).
		First(&task).Error; err != nil {
		helpers.NotFound(c, "Task tidak ditemukan", nil)
		return
	}

	var input TaskInput

	if err := c.ShouldBindJSON(&input); err != nil {
		helpers.BadRequest(c, "Data tidak valid", gin.H{
			"error": err.Error(),
		})
		return
	}

	task.Title = input.Title
	task.Description = input.Description
	task.Status = input.Status

	if err := config.DB.Save(&task).Error; err != nil {
		helpers.ServerError(c, "Gagal mengupdate task", gin.H{
			"error": err.Error(),
		})
		return
	}

	helpers.Success(c, "Task berhasil diupdate", task)
}

func DeleteTask(c *gin.Context) {
	id := c.Param("id")
	userID := c.GetFloat64("user_id")

	var task models.Task

	if err := config.DB.
		Where("id = ? AND user_id = ?", id, uint(userID)).
		First(&task).Error; err != nil {
		helpers.NotFound(c, "Task tidak ditemukan", nil)
		return
	}

	if err := config.DB.Delete(&task).Error; err != nil {
		helpers.ServerError(c, "Gagal menghapus task", gin.H{
			"error": err.Error(),
		})
		return
	}

	helpers.Success(c, "Task berhasil dihapus", nil)
}
