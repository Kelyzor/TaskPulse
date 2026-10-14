package handlers

import (
	"os"
	"strconv"
	"taskpulse/internal/models"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func createTestUser(t *testing.T, db *gorm.DB, userId uint) models.User {
	t.Helper()

	hashedPassword, err := HashPassword("password123")
	require.NoError(t, err)

	user := models.User{
		Email:        "test" + strconv.Itoa(int(userId)) + "@example.com",
		PasswordHash: hashedPassword,
	}

	require.NoError(t, db.Create(&user).Error)

	return user
}

func createTestTask(t *testing.T, db *gorm.DB, userId uint, taskId uint, status string, priority string) models.Task {
	t.Helper()

	task := models.Task{
		UserID:      userId,
		Title:       "Test Task Number " + strconv.Itoa(int(taskId)),
		Description: "This is a test task number " + strconv.Itoa(int(taskId)),
		Status:      status,
		Priority:    priority,
	}

	require.NoError(t, db.Create(&task).Error)

	return task
}

func getTokenForTestUser(t *testing.T, user models.User) string {
	t.Helper()

	claims := models.Claims{
		Email: user.Email,
	}
	t.Setenv("JWT_SECRET", "...")
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(os.Getenv("JWT_SECRET")))
	require.NoError(t, err)

	return token
}

func setupTestHandler(t *testing.T) (Handler, *gorm.DB) {
	t.Helper()

	db := setupTestDB(t)

	handler := Handler{
		DB:     db,
		Logger: zap.NewNop(),
	}

	gin.SetMode(gin.TestMode)

	return handler, db
}
