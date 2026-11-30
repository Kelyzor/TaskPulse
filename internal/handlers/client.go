package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"taskpulse/internal/models"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func validateClientName(c *gin.Context, rawName string) (string, bool) {
	name := strings.TrimSpace(rawName)
	if name == "" {
		ErrorResponse(c, http.StatusBadRequest, "name is required")
		return "", false
	}
	nameLength := utf8.RuneCountInString(name)
	if nameLength > 255 {
		ErrorResponse(c, http.StatusBadRequest, "name must be 255 characters or fewer")
		return "", false
	}
	return name, true
}

// GetClients godoc
// @Summary      Get current user's clients
// @Tags         clients
// @Produce      json
// @Security     BearerAuth
// @Success      200 {array} models.Client
// @Failure      401 {object} map[string]string
// @Failure      500 {object} map[string]string
// @Router       /api/v1/clients [get]
func (h Handler) GetClients(c *gin.Context) {
	user, err := h.GetFromUserContext(c)
	if err != nil {
		ErrorResponse(c, http.StatusUnauthorized, err.Error())
		return
	}

	var clients []models.Client
	if result := h.DB.Where("user_id = ?", user.ID).Order("id ASC").Find(&clients); result.Error != nil {
		h.Logger.Error("failed to fetch clients", zap.Error(result.Error))
		ErrorResponse(c, http.StatusInternalServerError, "failed to fetch clients")
		return
	}
	SuccessResponse(c, http.StatusOK, clients)
}

// CreateClient godoc
// @Summary      Create client
// @Tags         clients
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body models.CreateClientInput true "Client data"
// @Success      201 {object} models.Client
// @Failure      400 {object} map[string]string
// @Failure      401 {object} map[string]string
// @Failure      500 {object} map[string]string
// @Router       /api/v1/clients [post]
func (h Handler) CreateClient(c *gin.Context) {
	user, err := h.GetFromUserContext(c)
	if err != nil {
		ErrorResponse(c, http.StatusUnauthorized, err.Error())
		return
	}

	var input models.CreateClientInput
	if err := c.ShouldBindJSON(&input); err != nil {
		ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	name, ok := validateClientName(c, input.Name)
	if !ok {
		return
	}

	client := models.Client{UserID: user.ID, Name: name}
	if result := h.DB.Create(&client); result.Error != nil {
		h.Logger.Error("failed to create client", zap.Error(result.Error))
		ErrorResponse(c, http.StatusInternalServerError, "failed to create client")
		return
	}
	SuccessResponse(c, http.StatusCreated, client)
}

// GetClient godoc
// @Summary      Get client
// @Tags         clients
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "Client ID"
// @Success      200 {object} models.Client
// @Failure      401 {object} map[string]string
// @Failure      404 {object} map[string]string
// @Router       /api/v1/clients/{id} [get]
func (h Handler) GetClient(c *gin.Context) {
	user, err := h.GetFromUserContext(c)
	if err != nil {
		ErrorResponse(c, http.StatusUnauthorized, err.Error())
		return
	}

	clientID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || clientID == 0 {
		ErrorResponse(c, http.StatusBadRequest, "invalid client id")
		return
	}

	var client models.Client
	if result := h.DB.Where("id = ? AND user_id = ?", clientID, user.ID).First(&client); result.Error != nil {
		ErrorResponse(c, http.StatusNotFound, "client not found")
		return
	}
	SuccessResponse(c, http.StatusOK, client)
}

// UpdateClient godoc
// @Summary      Rename client
// @Tags         clients
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "Client ID"
// @Param        request body models.UpdateClientInput true "Client data"
// @Success      200 {object} models.Client
// @Failure      400 {object} map[string]string
// @Failure      401 {object} map[string]string
// @Failure      404 {object} map[string]string
// @Failure      500 {object} map[string]string
// @Router       /api/v1/clients/{id} [put]
func (h Handler) UpdateClient(c *gin.Context) {
	user, err := h.GetFromUserContext(c)
	if err != nil {
		ErrorResponse(c, http.StatusUnauthorized, err.Error())
		return
	}

	clientID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || clientID == 0 {
		ErrorResponse(c, http.StatusBadRequest, "invalid client id")
		return
	}

	var client models.Client
	if result := h.DB.Where("id = ? AND user_id = ?", clientID, user.ID).First(&client); result.Error != nil {
		ErrorResponse(c, http.StatusNotFound, "client not found")
		return
	}

	var input models.UpdateClientInput
	if err := c.ShouldBindJSON(&input); err != nil {
		ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	name, ok := validateClientName(c, input.Name)
	if !ok {
		return
	}

	if result := h.DB.Model(&client).Update("name", name); result.Error != nil {
		h.Logger.Error("failed to update client", zap.Error(result.Error))
		ErrorResponse(c, http.StatusInternalServerError, "failed to update client")
		return
	}
	client.Name = name
	SuccessResponse(c, http.StatusOK, client)
}

// DeleteClient godoc
// @Summary      Delete client and unlink tasks
// @Tags         clients
// @Produce      json
// @Security     BearerAuth
// @Param        id path int true "Client ID"
// @Success      200 {object} map[string]string
// @Failure      401 {object} map[string]string
// @Failure      404 {object} map[string]string
// @Failure      500 {object} map[string]string
// @Router       /api/v1/clients/{id} [delete]
func (h Handler) DeleteClient(c *gin.Context) {
	user, err := h.GetFromUserContext(c)
	if err != nil {
		ErrorResponse(c, http.StatusUnauthorized, err.Error())
		return
	}

	clientID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || clientID == 0 {
		ErrorResponse(c, http.StatusBadRequest, "invalid client id")
		return
	}

	err = h.DB.Transaction(func(tx *gorm.DB) error {
		var client models.Client
		if result := tx.Where("id = ? AND user_id = ?", clientID, user.ID).First(&client); result.Error != nil {
			return result.Error
		}
		if result := tx.Model(&models.Task{}).Where("user_id = ? AND client_id = ?", user.ID, client.ID).Update("client_id", nil); result.Error != nil {
			return result.Error
		}
		if result := tx.Delete(&client); result.Error != nil {
			return result.Error
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ErrorResponse(c, http.StatusNotFound, "client not found")
			return
		}
		h.Logger.Error("failed to delete client", zap.Error(err))
		ErrorResponse(c, http.StatusInternalServerError, "failed to delete client")
		return
	}

	SuccessResponse(c, http.StatusOK, gin.H{"message": "client deleted"})
}
