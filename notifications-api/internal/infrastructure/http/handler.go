package http

import (
	"net/http"

	"notifications-api/internal/domain"
	"notifications-api/internal/infrastructure/http/middleware"
	"notifications-api/internal/usecases"

	"github.com/gin-gonic/gin"
)

type APIError struct {
	Error string `json:"error" example:"mensaje descriptivo del error"`
}

type NotificationHandler struct {
	notifService *usecases.NotificationService
}

func NewNotificationHandler(notifService *usecases.NotificationService) *NotificationHandler {
	return &NotificationHandler{notifService: notifService}
}

func (h *NotificationHandler) RegisterRoutes(r *gin.Engine) {
	// Logger Estructurado Global
	r.Use(middleware.StructuredLoggerMiddleware("notifications-service"))

	r.GET("/status", h.Status)

	api := r.Group("/notifications")
	api.Use(middleware.InternalSecurityMiddleware())
	{
		api.POST("", h.SendNotification)
	}
}

func (h *NotificationHandler) Status(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "UP"})
}

func (h *NotificationHandler) SendNotification(c *gin.Context) {
	var notif domain.Notification
	if err := c.ShouldBindJSON(&notif); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.notifService.SendNotification(&notif); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Notificación procesada y enviada correctamente"})
}