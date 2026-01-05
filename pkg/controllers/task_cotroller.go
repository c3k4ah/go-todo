package controllers

import (
	"net/http"
	"strconv"

	"github.com/c3k4ah/go-todo/pkg/config"
	"github.com/c3k4ah/go-todo/pkg/models"
	"github.com/c3k4ah/go-todo/pkg/utils"
	"github.com/gin-gonic/gin"
)

func CreateTask(c *gin.Context) {
	var task models.Task
	utils.ParseBody(c.Request, &task)
	config.GetDB().Create(&task)
	c.JSON(http.StatusOK, task)
}

func GetTaskById(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid task ID"})
		return
	}
	task, db := models.GetTaskById(uint(id))
	if db.RecordNotFound() {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}
	c.JSON(http.StatusOK, task)
}

func GetAllTasks(c *gin.Context) {
	tasks := models.GetAllTasks()
	c.JSON(http.StatusOK, tasks)
}

func UpdateTask(c *gin.Context) {

	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid task ID"})
		return
	}

	var task models.Task
	db := config.GetDB()

	if err := db.First(&task, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}

	// Prendre en compte les nullables
	type UpdateTaskInput struct {
		Title       *string `json:"title"`
		Description *string `json:"description"`
		Completed   *bool   `json:"completed"`
	}

	var input UpdateTaskInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	if input.Title != nil {
		task.Title = *input.Title
	}

	if input.Description != nil {
		task.Description = *input.Description
	}

	if input.Completed != nil {
		task.Completed = *input.Completed
	}

	if err := db.Save(&task).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update task"})
		return
	}

	c.JSON(http.StatusOK, task)
}

func DeleteTask(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid task ID"})
		return
	}
	task, db := models.GetTaskById(uint(id))
	if db.RecordNotFound() {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}
	config.GetDB().Delete(&task)
	c.JSON(http.StatusOK, gin.H{"message": "Task deleted successfully"})
}
