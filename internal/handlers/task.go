package handlers

import (
	"net/http"
	"strconv"
	"time"

	"taskpulse/internal/models"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type CreateTaskInput struct {
	Title       string     `json:"title" binding:"required,min=1,max=255"`
	ClientID    *uint      `json:"client_id"`
	Description string     `json:"description" binding:"max=1000"`
	Status      string     `json:"status" binding:"omitempty,oneof=pending in_progress done"`
	Priority    string     `json:"priority" binding:"omitempty,oneof=low medium high"`
	DueDate     *time.Time `json:"due_date"`
}

type UpdateTaskInput struct {
	Title       string     `json:"title" binding:"required,min=1,max=255"`
	ClientID    *uint      `json:"client_id"`
	Description string     `json:"description" binding:"max=1000"`
	Status      string     `json:"status" binding:"omitempty,oneof=pending in_progress done"`
	Priority    string     `json:"priority" binding:"omitempty,oneof=low medium high"`
	DueDate     *time.Time `json:"due_date"`
}

// GetTasks godoc
// @Summary      Get user tasks
// @Tags         tasks
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        page   query     int    false  "Page number"
// @Param        limit  query     int    false  "Items per page"
// @Param        status query     string false  "Filter by status"
// @Success      200    {array}   models.Task
// @Failure      401    {object}  map[string]string
// @Failure      500    {object}  map[string]string
// @Router       /api/v1/tasks [get]
func (h Handler) GetTasks(c *gin.Context) {
	user, err := h.GetFromUserContext(c)

	if err != nil {
		h.Logger.Error("failed to get user", zap.Error(err))
		ErrorResponse(c, http.StatusUnauthorized, err.Error())
		return
	}

	status := c.Query("status")

	query := h.DB.Where("user_id = ?", user.ID)
	if status != "" {
		query = query.Where("status = ?", status)
	}

	page := c.DefaultQuery("page", "1")
	limit := c.DefaultQuery("limit", "10")

	pageInt, _ := strconv.Atoi(page)
	limitInt, _ := strconv.Atoi(limit)

	offset := (pageInt - 1) * limitInt

	var tasks []models.Task
	if result := query.
		Order("id ASC").
		Offset(offset).
		Limit(limitInt).
		Find(&tasks); result.Error != nil {
		h.Logger.Error("failed to fetch tasks list", zap.Error(result.Error))
		ErrorResponse(c, http.StatusInternalServerError, result.Error.Error())
		return
	}

	h.Logger.Info("tasks list fetched successfully", zap.Int("count", len(tasks)))
	SuccessResponse(c, http.StatusOK, tasks)
}

// CreateTask godoc
// @Summary      Create task
// @Tags         tasks
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request  body      handlers.CreateTaskInput  true  "Task data"
// @Success      201      {object}  models.Task
// @Failure      400      {object}  map[string]string
// @Failure      401      {object}  map[string]string
// @Failure      500      {object}  map[string]string
// @Router       /api/v1/tasks [post]
func (h Handler) CreateTask(c *gin.Context) {
	user, err := h.GetFromUserContext(c)

	if err != nil {
		h.Logger.Error("failed to get user", zap.Error(err))
		ErrorResponse(c, http.StatusUnauthorized, err.Error())
		return
	}

	var taskInput CreateTaskInput

	if err := c.ShouldBindJSON(&taskInput); err != nil {
		h.Logger.Error("invalid task input", zap.Error(err))
		ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	task := models.Task{
		UserID:      user.ID,
		ClientID:    taskInput.ClientID,
		Title:       taskInput.Title,
		Description: taskInput.Description,
		Status:      taskInput.Status,
		Priority:    taskInput.Priority,
		DueDate:     taskInput.DueDate,
	}

	if taskInput.ClientID != nil {
		var client models.Client
		if result := h.DB.Where("id = ? AND user_id = ?", *taskInput.ClientID, user.ID).First(&client); result.Error != nil {
			ErrorResponse(c, http.StatusNotFound, "client not found")
			return
		}
	}

	if result := h.DB.Create(&task); result.Error != nil {
		h.Logger.Error("failed to create task", zap.Error(result.Error))
		ErrorResponse(c, http.StatusInternalServerError, result.Error.Error())
		return
	}

	h.Logger.Info("task successfully created")
	SuccessResponse(c, http.StatusCreated, task)
}

// GetTask godoc
// @Summary      Get task by ID
// @Tags         tasks
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      int  true  "Task ID"
// @Success      200  {object}  models.Task
// @Failure      401  {object}  map[string]string
// @Failure      403  {object}  map[string]string
// @Failure      404  {object}  map[string]string
// @Router       /api/v1/tasks/{id} [get]
func (h Handler) GetTask(c *gin.Context) {
	user, err := h.GetFromUserContext(c)

	if err != nil {
		h.Logger.Error("failed to get user", zap.Error(err))
		ErrorResponse(c, http.StatusUnauthorized, err.Error())
		return
	}

	taskID := c.Param("id")

	var task models.Task

	if result := h.DB.Where("id = ?", taskID).First(&task); result.Error != nil {
		h.Logger.Error("task not found", zap.Error(result.Error))
		ErrorResponse(c, http.StatusNotFound, "task not found")
		return
	}

	if user.ID != task.UserID {
		h.Logger.Warn("user access denied", zap.String("email", user.Email))
		ErrorResponse(c, http.StatusForbidden, "Access denied")
		return
	}

	h.Logger.Info("task fetched successfully", zap.String("email", user.Email))
	SuccessResponse(c, http.StatusOK, task)
}

// UpdateTask godoc
// @Summary      Update task
// @Tags         tasks
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id       path      int                      true  "Task ID"
// @Param        request  body      handlers.UpdateTaskInput  true  "Updated data"
// @Success      200      {object}  models.Task
// @Failure      400      {object}  map[string]string
// @Failure      401      {object}  map[string]string
// @Failure      403      {object}  map[string]string
// @Failure      404      {object}  map[string]string
// @Failure      500      {object}  map[string]string
// @Router       /api/v1/tasks/{id} [put]
func (h Handler) UpdateTask(c *gin.Context) {
	user, err := h.GetFromUserContext(c)

	if err != nil {
		h.Logger.Error("failed to get user", zap.Error(err))
		ErrorResponse(c, http.StatusUnauthorized, err.Error())
		return
	}

	taskID := c.Param("id")

	var task models.Task

	if result := h.DB.Where("id = ?", taskID).First(&task); result.Error != nil {
		h.Logger.Error("task not found", zap.Error(result.Error))
		ErrorResponse(c, http.StatusNotFound, "task not found")
		return
	}

	if task.UserID != user.ID {
		h.Logger.Warn("user access denied", zap.String("email", user.Email))
		ErrorResponse(c, http.StatusForbidden, "Access denied")
		return
	}

	var updateInput UpdateTaskInput

	if err := c.ShouldBindJSON(&updateInput); err != nil {
		h.Logger.Error("invalid task input", zap.Error(err))
		ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	if updateInput.ClientID != nil {
		var client models.Client
		if result := h.DB.Where("id = ? AND user_id = ?", *updateInput.ClientID, user.ID).First(&client); result.Error != nil {
			ErrorResponse(c, http.StatusNotFound, "client not found")
			return
		}
	}

	updates := models.Task{
		Title:       updateInput.Title,
		Description: updateInput.Description,
		Status:      updateInput.Status,
		Priority:    updateInput.Priority,
		DueDate:     updateInput.DueDate,
	}
	if result := h.DB.Model(&task).Updates(updates).Scan(&task); result.Error != nil {
		h.Logger.Error("failed to update task", zap.Error(result.Error))
		ErrorResponse(c, http.StatusInternalServerError, result.Error.Error())
		return
	}

	if updateInput.ClientID != nil {
		if result := h.DB.Model(&task).Update("client_id", *updateInput.ClientID); result.Error != nil {
			h.Logger.Error("failed to update task client", zap.Error(result.Error))
			ErrorResponse(c, http.StatusInternalServerError, result.Error.Error())
			return
		}
		task.ClientID = updateInput.ClientID
	}

	h.Logger.Info("task successfully updated", zap.String("email", user.Email))
	SuccessResponse(c, http.StatusOK, task)
}

// DeleteTask godoc
// @Summary      Delete task
// @Tags         tasks
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      int  true  "Task ID"
// @Success      200  {object}  map[string]string
// @Failure      401  {object}  map[string]string
// @Failure      403  {object}  map[string]string
// @Failure      404  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /api/v1/tasks/{id} [delete]
func (h Handler) DeleteTask(c *gin.Context) {
	user, err := h.GetFromUserContext(c)

	if err != nil {
		h.Logger.Error("failed to get user", zap.Error(err))
		ErrorResponse(c, http.StatusUnauthorized, err.Error())
		return
	}

	taskID := c.Param("id")
	var task models.Task

	if result := h.DB.Where("id = ?", taskID).First(&task); result.Error != nil {
		h.Logger.Error("task not found", zap.Error(result.Error))
		ErrorResponse(c, http.StatusNotFound, "task not found")
		return
	}

	if task.UserID != user.ID {
		h.Logger.Warn("user access denied", zap.String("email", user.Email))
		ErrorResponse(c, http.StatusForbidden, "Access denied")
		return
	}

	if result := h.DB.Delete(&task); result.Error != nil {
		h.Logger.Error("failed to delete task", zap.Error(result.Error))
		ErrorResponse(c, http.StatusInternalServerError, result.Error.Error())
		return
	}

	h.Logger.Info("task successfully deleted", zap.String("email", user.Email))
	SuccessResponse(c, http.StatusOK, gin.H{"message": "task deleted"})
}
