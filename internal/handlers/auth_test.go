package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"taskpulse/internal/middleware"
	"taskpulse/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gormLogger "gorm.io/gorm/logger"
)

func setupTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: gormLogger.Default.LogMode(gormLogger.Silent),
	})
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	db.AutoMigrate(&models.User{}, &models.Task{})

	return db
}

func TestRegisterUser_Success(t *testing.T) {
	handler, _ := setupTestHandler(t)

	router := gin.Default()
	router.POST("/register", handler.RegisterUser)

	input := models.RegisterInput{
		Email:    "test@example.com",
		Password: "password123",
	}
	body, _ := json.Marshal(input)

	req := httptest.NewRequest("POST", "/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestRegisterUser_DuplicateEmail(t *testing.T) {
	handler, db := setupTestHandler(t)

	createTestUser(t, db, 1)

	router := gin.Default()
	router.POST("/register", handler.RegisterUser)

	input := models.RegisterInput{
		Email:    "test1@example.com",
		Password: "password123",
	}
	body, _ := json.Marshal(input)

	req := httptest.NewRequest("POST", "/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusConflict, w.Code)
}

func TestLoginUser_Success(t *testing.T) {
	handler, db := setupTestHandler(t)

	createTestUser(t, db, 1)

	router := gin.Default()
	router.POST("/login", handler.LoginUser)

	input := models.RegisterInput{
		Email:    "test1@example.com",
		Password: "password123",
	}
	body, _ := json.Marshal(input)

	req := httptest.NewRequest("POST", "/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestLoginUser_InvalidPassword(t *testing.T) {
	handler, db := setupTestHandler(t)

	createTestUser(t, db, 1)

	router := gin.Default()
	router.POST("/login", handler.LoginUser)

	input := models.RegisterInput{
		Email:    "test@example.com",
		Password: "invalidPassword",
	}
	body, _ := json.Marshal(input)

	req := httptest.NewRequest("POST", "/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestLoginUser_InvalidEmail(t *testing.T) {
	handler, db := setupTestHandler(t)

	createTestUser(t, db, 1)

	router := gin.Default()
	router.POST("/login", handler.LoginUser)

	input := models.RegisterInput{
		Email:    "wrondTest@example.com",
		Password: "password123",
	}
	body, _ := json.Marshal(input)

	req := httptest.NewRequest("POST", "/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestLoginUser_BadRequest_InvalidJSON(t *testing.T) {
	handler, _ := setupTestHandler(t)

	router := gin.Default()
	router.POST("/login", handler.LoginUser)

	req := httptest.NewRequest("POST", "/login", bytes.NewBufferString(`{"email":`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestLoginUser_InternalServerError_UserLookup(t *testing.T) {
	handler, db := setupTestHandler(t)

	router := gin.Default()
	router.POST("/login", handler.LoginUser)

	input := models.RegisterInput{
		Email:    "test1@example.com",
		Password: "password123",
	}
	body, _ := json.Marshal(input)

	require.NoError(t, db.Migrator().DropTable(&models.User{}))
	req := httptest.NewRequest("POST", "/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestLoginUser_Unauthorized_InvalidPassword(t *testing.T) {
	handler, db := setupTestHandler(t)
	user := createTestUser(t, db, 1)

	router := gin.Default()
	router.POST("/login", handler.LoginUser)

	input := models.RegisterInput{
		Email:    user.Email,
		Password: "invalid_password",
	}
	body, err := json.Marshal(input)
	require.NoError(t, err)

	req := httptest.NewRequest("POST", "/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestGetMe_Success(t *testing.T) {
	handler, db := setupTestHandler(t)

	user := createTestUser(t, db, 1)
	token := getTokenForTestUser(t, user)

	router := gin.Default()
	router.GET("/me", middleware.AuthMiddleware(), handler.GetMe)

	req := httptest.NewRequest("GET", "/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestGetUsers_Success(t *testing.T) {
	handler, db := setupTestHandler(t)

	createTestUser(t, db, 1)

	router := gin.Default()
	router.GET("/", handler.GetUsers)

	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestGetUsers_InternalServerError(t *testing.T) {
	handler, db := setupTestHandler(t)

	createTestUser(t, db, 1)

	router := gin.Default()
	router.GET("/", handler.GetUsers)

	require.NoError(t, db.Migrator().DropTable(&models.User{}))
	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestDeleteUser_Success(t *testing.T) {
	handler, db := setupTestHandler(t)

	user := createTestUser(t, db, 1)

	router := gin.Default()
	router.DELETE("/deleteUser/:id", handler.DeleteUser)

	req := httptest.NewRequest("DELETE", "/deleteUser/"+strconv.Itoa(int(user.ID)), nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestDeleteUser_InternalServerError(t *testing.T) {
	handler, db := setupTestHandler(t)

	user := createTestUser(t, db, 1)

	router := gin.Default()
	router.DELETE("/deleteUser/:id", handler.DeleteUser)

	require.NoError(t, db.Migrator().DropTable(&models.User{}))
	req := httptest.NewRequest("DELETE", "/deleteUser/"+strconv.Itoa(int(user.ID)), nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
