package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"taskpulse/internal/middleware"
	"taskpulse/internal/models"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type TaskResponse struct {
	ID          uint   `json:"id"`
	UserID      uint   `json:"user_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`
	Priority    string `json:"priority"`
}

// --------------------------------------------------------------------------------------
// Error
// ------------------------------------------------------------------------------

func TestGetTasks_Unauthorized_NoToken(t *testing.T) {
	handler, _ := setupTestHandler(t)

	router := gin.Default()
	router.GET("/", middleware.AuthMiddleware(), handler.GetTasks)

	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestGetTasks_Unauthorized_InvalidToken(t *testing.T) {
	handler, _ := setupTestHandler(t)

	router := gin.Default()
	router.GET("/", middleware.AuthMiddleware(), handler.GetTasks)

	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Authorization", "Bearer invalid-token")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestGetTasks_Unauthorized_MissingUserContext(t *testing.T) {
	handler, _ := setupTestHandler(t)

	router := gin.Default()
	router.GET("/", handler.GetTasks)

	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestGetTasks_InternalServerError_OnTasksLookup(t *testing.T) {
	handler, db := setupTestHandler(t)

	user := createTestUser(t, db, 1)

	token := getTokenForTestUser(t, user)

	router := gin.Default()
	router.GET("/", middleware.AuthMiddleware(), handler.GetTasks)

	require.NoError(t, db.Migrator().DropTable(&models.Task{}))
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestCreateTask_Unauthorized_NoToken(t *testing.T) {
	handler, _ := setupTestHandler(t)

	router := gin.Default()
	router.POST("/", middleware.AuthMiddleware(), handler.CreateTask)

	taskInput := CreateTaskInput{
		Title:       "New Task",
		Description: "This is a new task",
		Status:      "pending",
		Priority:    "medium",
	}
	body, _ := json.Marshal(taskInput)

	req := httptest.NewRequest("POST", "/", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestCreateTask_Unauthorized_InvalidToken(t *testing.T) {
	handler, _ := setupTestHandler(t)

	router := gin.Default()
	router.POST("/", middleware.AuthMiddleware(), handler.CreateTask)

	taskInput := CreateTaskInput{
		Title:       "New Task",
		Description: "This is a new task",
		Status:      "pending",
		Priority:    "medium",
	}
	body, _ := json.Marshal(taskInput)

	req := httptest.NewRequest("POST", "/", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer invalid-token")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestCreateTask_Unauthorized_MissingUserContext(t *testing.T) {
	handler, _ := setupTestHandler(t)

	router := gin.Default()
	router.POST("/", handler.CreateTask)

	taskInput := CreateTaskInput{
		Title:       "New Task",
		Description: "This is a new task",
		Status:      "pending",
		Priority:    "medium",
	}
	body, _ := json.Marshal(taskInput)

	req := httptest.NewRequest("POST", "/", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestCreateTask_BadRequest_InvalidInput(t *testing.T) {
	handler, db := setupTestHandler(t)

	user := createTestUser(t, db, 1)

	token := getTokenForTestUser(t, user)

	router := gin.Default()
	router.POST("/", middleware.AuthMiddleware(), handler.CreateTask)

	invalidInput := map[string]interface{}{
		"title": 123,
	}
	body, _ := json.Marshal(invalidInput)

	req := httptest.NewRequest("POST", "/", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	var count int64

	require.NoError(t, db.Model(&models.Task{}).Count(&count).Error)
	assert.Equal(t, int64(0), count)
}

func TestCreateTask_InternalServerError_DBError(t *testing.T) {
	handler, db := setupTestHandler(t)

	user := createTestUser(t, db, 1)

	token := getTokenForTestUser(t, user)

	router := gin.Default()
	router.POST("/", middleware.AuthMiddleware(), handler.CreateTask)

	taskInput := CreateTaskInput{
		Title:       "New Task",
		Description: "This is a new task",
		Status:      "pending",
		Priority:    "medium",
	}
	body, _ := json.Marshal(taskInput)

	require.NoError(t, db.Migrator().DropTable(&models.Task{}))
	req := httptest.NewRequest("POST", "/", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestGetTask_Unauthorized_NoToken(t *testing.T) {
	handler, _ := setupTestHandler(t)

	router := gin.Default()
	router.GET("/:id", middleware.AuthMiddleware(), handler.GetTask)

	req := httptest.NewRequest("GET", "/1", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestGetTask_Unauthorized_InvalidToken(t *testing.T) {
	handler, _ := setupTestHandler(t)

	router := gin.Default()
	router.GET("/:id", middleware.AuthMiddleware(), handler.GetTask)

	req := httptest.NewRequest("GET", "/1", nil)
	req.Header.Set("Authorization", "Bearer invalid-token")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestGetTask_Unauthorized_MissingUserContext(t *testing.T) {
	handler, _ := setupTestHandler(t)

	router := gin.Default()
	router.GET("/:id", handler.GetTask)

	req := httptest.NewRequest("GET", "/1", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

// --------------------------------------------------------------------------------------
// Success
// ------------------------------------------------------------------------------

func TestGetTasks_Success_NoTasks(t *testing.T) {
	handler, db := setupTestHandler(t)

	user := createTestUser(t, db, 1)
	token := getTokenForTestUser(t, user)

	router := gin.Default()
	router.GET("/", middleware.AuthMiddleware(), handler.GetTasks)

	req := httptest.NewRequest("GET", "/?page=1&limit=10", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)

	assert.JSONEq(t, "[]", w.Body.String())
}

func TestGetTasks_Success_OneTask(t *testing.T) {
	handler, db := setupTestHandler(t)

	user := createTestUser(t, db, 1)

	createTestTask(t, db, user.ID, 1, "pending", "medium")

	token := getTokenForTestUser(t, user)

	router := gin.Default()
	router.GET("/", middleware.AuthMiddleware(), handler.GetTasks)

	req := httptest.NewRequest("GET", "/?page=1&limit=10", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)

	var tasks []TaskResponse
	err := json.Unmarshal(w.Body.Bytes(), &tasks)
	require.NoError(t, err)

	require.Len(t, tasks, 1)
	assert.Equal(t, user.ID, tasks[0].UserID)
	assert.Equal(t, "Test Task Number 1", tasks[0].Title)
	assert.Equal(t, "This is a test task number 1", tasks[0].Description)
	assert.Equal(t, "pending", tasks[0].Status)
	assert.Equal(t, "medium", tasks[0].Priority)
}

func TestGetTasks_Success_OnlyOwnedTasks(t *testing.T) {
	handler, db := setupTestHandler(t)

	user1 := createTestUser(t, db, 1)
	user2 := createTestUser(t, db, 2)

	task1 := createTestTask(t, db, user1.ID, 1, "pending", "medium")
	createTestTask(t, db, user2.ID, 2, "done", "high")

	token := getTokenForTestUser(t, user1)

	router := gin.Default()
	router.GET("/", middleware.AuthMiddleware(), handler.GetTasks)

	req := httptest.NewRequest("GET", "/?page=1&limit=10", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)

	var tasks []TaskResponse
	err := json.Unmarshal(w.Body.Bytes(), &tasks)
	require.NoError(t, err)

	require.Len(t, tasks, 1)
	assert.Equal(t, task1.ID, tasks[0].ID)
	assert.Equal(t, user1.ID, tasks[0].UserID)
	assert.Equal(t, "Test Task Number 1", tasks[0].Title)
	assert.Equal(t, "This is a test task number 1", tasks[0].Description)
	assert.Equal(t, "pending", tasks[0].Status)
	assert.Equal(t, "medium", tasks[0].Priority)
}

func TestGetTasks_Success_Pagination(t *testing.T) {
	handler, db := setupTestHandler(t)

	user := createTestUser(t, db, 1)

	for i := 1; i <= 15; i++ {
		createTestTask(t, db, user.ID, uint(i), "pending", "medium")
	}

	token := getTokenForTestUser(t, user)

	router := gin.Default()
	router.GET("/", middleware.AuthMiddleware(), handler.GetTasks)

	req := httptest.NewRequest("GET", "/?page=2&limit=5", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)

	var tasks []TaskResponse
	err := json.Unmarshal(w.Body.Bytes(), &tasks)
	require.NoError(t, err)

	require.Len(t, tasks, 5)
	assert.Equal(t, "Test Task Number 6", tasks[0].Title)
	assert.Equal(t, "Test Task Number 7", tasks[1].Title)
	assert.Equal(t, "Test Task Number 8", tasks[2].Title)
	assert.Equal(t, "Test Task Number 9", tasks[3].Title)
	assert.Equal(t, "Test Task Number 10", tasks[4].Title)
}

func TestGetTasks_Success_FilterByStatus(t *testing.T) {
	handler, db := setupTestHandler(t)

	user := createTestUser(t, db, 1)

	createTestTask(t, db, user.ID, 1, "pending", "medium")
	createTestTask(t, db, user.ID, 2, "done", "high")

	token := getTokenForTestUser(t, user)

	router := gin.Default()
	router.GET("/", middleware.AuthMiddleware(), handler.GetTasks)

	req := httptest.NewRequest("GET", "/?status=pending", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)

	var tasks []TaskResponse
	err := json.Unmarshal(w.Body.Bytes(), &tasks)
	require.NoError(t, err)

	require.Len(t, tasks, 1)
	assert.Equal(t, "Test Task Number 1", tasks[0].Title)
	assert.Equal(t, "pending", tasks[0].Status)
}

func TestCreateTask_Success(t *testing.T) {
	handler, db := setupTestHandler(t)

	user := createTestUser(t, db, 1)
	token := getTokenForTestUser(t, user)

	router := gin.Default()
	router.POST("/", middleware.AuthMiddleware(), handler.CreateTask)

	taskInput := CreateTaskInput{
		Title:       "New Task",
		Description: "This is a new task",
		Status:      "pending",
		Priority:    "medium",
	}
	body, _ := json.Marshal(taskInput)

	req := httptest.NewRequest("POST", "/", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusCreated, w.Code)
	var createdTask TaskResponse
	err := json.Unmarshal(w.Body.Bytes(), &createdTask)
	require.NoError(t, err)

	assert.Equal(t, user.ID, createdTask.UserID)
	assert.Equal(t, "New Task", createdTask.Title)
	assert.Equal(t, "This is a new task", createdTask.Description)
	assert.Equal(t, "pending", createdTask.Status)
	assert.Equal(t, "medium", createdTask.Priority)
}

func TestGetTask_Success(t *testing.T) {
	handler, db := setupTestHandler(t)

	user := createTestUser(t, db, 1)
	task := createTestTask(t, db, user.ID, 1, "pending", "medium")
	token := getTokenForTestUser(t, user)

	router := gin.Default()
	router.GET("/:id", middleware.AuthMiddleware(), handler.GetTask)

	req := httptest.NewRequest("GET", "/"+strconv.Itoa(int(task.ID)), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)

	var fetchedTask TaskResponse
	err := json.Unmarshal(w.Body.Bytes(), &fetchedTask)
	require.NoError(t, err)

	assert.Equal(t, task.ID, fetchedTask.ID)
	assert.Equal(t, user.ID, fetchedTask.UserID)
	assert.Equal(t, "Test Task Number 1", fetchedTask.Title)
	assert.Equal(t, "This is a test task number 1", fetchedTask.Description)
	assert.Equal(t, "pending", fetchedTask.Status)
	assert.Equal(t, "medium", fetchedTask.Priority)
}

func TestUpdateTask_Success(t *testing.T) {
	handler, db := setupTestHandler(t)

	user := createTestUser(t, db, 1)
	task := createTestTask(t, db, user.ID, 1, "pending", "medium")
	token := getTokenForTestUser(t, user)

	router := gin.Default()
	router.PUT("/:id", middleware.AuthMiddleware(), handler.UpdateTask)

	updateInput := UpdateTaskInput{
		Title:       "Updated Task",
		Description: "This task has been updated",
		Status:      "done",
		Priority:    "high",
	}
	body, _ := json.Marshal(updateInput)

	req := httptest.NewRequest("PUT", "/"+strconv.Itoa(int(task.ID)), bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)

	var updatedTask TaskResponse
	err := json.Unmarshal(w.Body.Bytes(), &updatedTask)
	require.NoError(t, err)

	assert.Equal(t, task.ID, updatedTask.ID)
	assert.Equal(t, user.ID, updatedTask.UserID)
	assert.Equal(t, "Updated Task", updatedTask.Title)
	assert.Equal(t, "This task has been updated", updatedTask.Description)
	assert.Equal(t, "done", updatedTask.Status)
	assert.Equal(t, "high", updatedTask.Priority)
}

func TestDeleteTask_Success(t *testing.T) {
	handler, db := setupTestHandler(t)

	user := createTestUser(t, db, 1)
	task := createTestTask(t, db, user.ID, 1, "pending", "medium")
	token := getTokenForTestUser(t, user)

	router := gin.Default()
	router.DELETE("/:id", middleware.AuthMiddleware(), handler.DeleteTask)

	req := httptest.NewRequest("DELETE", "/"+strconv.Itoa(int(task.ID)), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.Equal(t, "task deleted", response["message"])

	var count int64
	require.NoError(t, db.Model(&models.Task{}).Where("id = ?", task.ID).Count(&count).Error)
	assert.Equal(t, int64(0), count)
}
