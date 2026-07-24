package usecases

import (
	"errors"
	"log"
	"notifications-api/internal/domain"
)

type NotificationService struct{}

func NewNotificationService() *NotificationService {
	return &NotificationService{}
}

func (s *NotificationService) SendNotification(notif *domain.Notification) error {
	if notif.Email == "" || notif.Message == "" {
		return errors.New("el correo y el mensaje son obligatorios para notificar")
	}

	// Simulamos el envío de un email o alerta en segundo plano
	log.Printf("[NOTIFICATIONS-API] 📧 Enviando correo a %s (User ID: %d): %s", notif.Email, notif.UserID, notif.Message)
	
	return nil
}