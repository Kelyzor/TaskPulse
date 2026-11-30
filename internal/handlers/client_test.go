package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"taskpulse/internal/middleware"
	"taskpulse/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func clientRequest(t *testing.T, router *gin.Engine, method, path, token string, body interface{}) *httptest.ResponseRecorder {
	t.Helper()
	var requestBody *bytes.Reader
	if body == nil {
		requestBody = bytes.NewReader(nil)
	} else {
		encoded, err := json.Marshal(body)
		require.NoError(t, err)
		requestBody = bytes.NewReader(encoded)
	}
	req := httptest.NewRequest(method, path, requestBody)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

func TestCreateAndGetClient(t *testing.T) {
	handler, db := setupTestHandler(t)
	user := createTestUser(t, db, 1)
	token := getTokenForTestUser(t, user)

	router := gin.Default()
	router.POST("/clients", middleware.AuthMiddleware(), handler.CreateClient)
	router.GET("/clients/:id", middleware.AuthMiddleware(), handler.GetClient)

	w := clientRequest(t, router, http.MethodPost, "/clients", token, models.CreateClientInput{Name: "Acme Studio"})
	require.Equal(t, http.StatusCreated, w.Code)

	var client models.Client
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &client))
	assert.Equal(t, user.ID, client.UserID)
	assert.Equal(t, "Acme Studio", client.Name)

	w = clientRequest(t, router, http.MethodGet, "/clients/"+strconv.Itoa(int(client.ID)), token, nil)
	require.Equal(t, http.StatusOK, w.Code)
}

func TestGetClientsEmptyAndOwned(t *testing.T) {
	handler, db := setupTestHandler(t)
	user1 := createTestUser(t, db, 1)
	user2 := createTestUser(t, db, 2)
	token1 := getTokenForTestUser(t, user1)

	require.NoError(t, db.Create(&models.Client{UserID: user2.ID, Name: "Other"}).Error)

	router := gin.Default()
	router.GET("/clients", middleware.AuthMiddleware(), handler.GetClients)

	w := clientRequest(t, router, http.MethodGet, "/clients", token1, nil)
	require.Equal(t, http.StatusOK, w.Code)
	assert.JSONEq(t, "[]", w.Body.String())

	require.NoError(t, db.Create(&models.Client{UserID: user1.ID, Name: "Owned"}).Error)
	w = clientRequest(t, router, http.MethodGet, "/clients", token1, nil)
	require.Equal(t, http.StatusOK, w.Code)

	var clients []models.Client
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &clients))
	require.Len(t, clients, 1)
	assert.Equal(t, "Owned", clients[0].Name)
}

func TestUpdateClient(t *testing.T) {
	handler, db := setupTestHandler(t)
	user := createTestUser(t, db, 1)
	client := models.Client{UserID: user.ID, Name: "Old Name"}
	require.NoError(t, db.Create(&client).Error)
	token := getTokenForTestUser(t, user)

	router := gin.Default()
	router.PUT("/clients/:id", middleware.AuthMiddleware(), handler.UpdateClient)

	w := clientRequest(t, router, http.MethodPut, "/clients/"+strconv.Itoa(int(client.ID)), token, models.UpdateClientInput{Name: "New Name"})
	require.Equal(t, http.StatusOK, w.Code)

	var updated models.Client
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &updated))
	assert.Equal(t, "New Name", updated.Name)
}

func TestDeleteClientUnlinksTasks(t *testing.T) {
	handler, db := setupTestHandler(t)
	user := createTestUser(t, db, 1)
	client := models.Client{UserID: user.ID, Name: "Acme"}
	require.NoError(t, db.Create(&client).Error)
	task := models.Task{UserID: user.ID, ClientID: &client.ID, Title: "Task", Status: "pending", Priority: "medium"}
	require.NoError(t, db.Create(&task).Error)
	token := getTokenForTestUser(t, user)

	router := gin.Default()
	router.DELETE("/clients/:id", middleware.AuthMiddleware(), handler.DeleteClient)

	w := clientRequest(t, router, http.MethodDelete, "/clients/"+strconv.Itoa(int(client.ID)), token, nil)
	require.Equal(t, http.StatusOK, w.Code)

	var updatedTask models.Task
	require.NoError(t, db.First(&updatedTask, task.ID).Error)
	assert.Nil(t, updatedTask.ClientID)

	var count int64
	require.NoError(t, db.Model(&models.Task{}).Where("id = ?", task.ID).Count(&count).Error)
	assert.Equal(t, int64(1), count)
}

func TestClientOwnershipAndDuplicateNames(t *testing.T) {
	handler, db := setupTestHandler(t)
	user1 := createTestUser(t, db, 1)
	user2 := createTestUser(t, db, 2)
	client1 := models.Client{UserID: user1.ID, Name: "Same"}
	client2 := models.Client{UserID: user1.ID, Name: "Same"}
	require.NoError(t, db.Create(&client1).Error)
	require.NoError(t, db.Create(&client2).Error)

	otherClient := models.Client{UserID: user2.ID, Name: "Other"}
	require.NoError(t, db.Create(&otherClient).Error)

	token1 := getTokenForTestUser(t, user1)
	token2 := getTokenForTestUser(t, user2)
	router := gin.Default()
	router.GET("/clients/:id", middleware.AuthMiddleware(), handler.GetClient)
	router.POST("/tasks", middleware.AuthMiddleware(), handler.CreateTask)

	w := clientRequest(t, router, http.MethodGet, "/clients/"+strconv.Itoa(int(otherClient.ID)), token1, nil)
	assert.Equal(t, http.StatusNotFound, w.Code)

	w = clientRequest(t, router, http.MethodPost, "/tasks", token1, CreateTaskInput{Title: "Forbidden Client", ClientID: &otherClient.ID})
	assert.Equal(t, http.StatusNotFound, w.Code)

	w = clientRequest(t, router, http.MethodGet, "/clients/"+strconv.Itoa(int(otherClient.ID)), token2, nil)
	assert.Equal(t, http.StatusOK, w.Code)

	var count int64
	require.NoError(t, db.Model(&models.Client{}).Where("name = ?", "Same").Count(&count).Error)
	assert.Equal(t, int64(2), count)
}

func TestCreateTaskWithAndWithoutClient(t *testing.T) {
	handler, db := setupTestHandler(t)
	user := createTestUser(t, db, 1)
	client := models.Client{UserID: user.ID, Name: "Owned"}
	require.NoError(t, db.Create(&client).Error)
	token := getTokenForTestUser(t, user)

	router := gin.Default()
	router.POST("/tasks", middleware.AuthMiddleware(), handler.CreateTask)

	w := clientRequest(t, router, http.MethodPost, "/tasks", token, CreateTaskInput{Title: "No Client"})
	require.Equal(t, http.StatusCreated, w.Code)
	var noClientTask models.Task
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &noClientTask))
	assert.Nil(t, noClientTask.ClientID)
	w = clientRequest(t, router, http.MethodPost, "/tasks", token, CreateTaskInput{Title: "With Client", ClientID: &client.ID})
	require.Equal(t, http.StatusCreated, w.Code)
	var linkedTask models.Task
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &linkedTask))
	require.NotNil(t, linkedTask.ClientID)
	assert.Equal(t, client.ID, *linkedTask.ClientID)
}

func TestClientNameValidation(t *testing.T) {
	handler, db := setupTestHandler(t)
	user := createTestUser(t, db, 1)
	token := getTokenForTestUser(t, user)

	router := gin.Default()
	router.POST("/clients", middleware.AuthMiddleware(), handler.CreateClient)

	w := clientRequest(t, router, http.MethodPost, "/clients", token, models.CreateClientInput{Name: "   "})
	assert.Equal(t, http.StatusBadRequest, w.Code)

	w = clientRequest(t, router, http.MethodPost, "/clients", token, models.CreateClientInput{Name: string(make([]byte, 256))})
	assert.Equal(t, http.StatusBadRequest, w.Code)

	w = clientRequest(t, router, http.MethodPost, "/clients", token, models.CreateClientInput{Name: strings.Repeat("界", 256)})
	assert.Equal(t, http.StatusBadRequest, w.Code)

	w = clientRequest(t, router, http.MethodPost, "/clients", token, models.CreateClientInput{Name: strings.Repeat("界", 255)})
	assert.Equal(t, http.StatusCreated, w.Code)
}
