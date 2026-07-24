package usecases_test

import (
	"testing"
	"notifications-api/internal/domain"
	"notifications-api/internal/usecases"
)

func TestSendNotification(t *testing.T) {
	service := usecases.NewNotificationService()

	// Caso 1: Notificación válida
	notif := &domain.Notification{
		UserID:  1,
		Email:   "test@test.com",
		Message: "Tu pedido ha sido creado con éxito",
	}

	err := service.SendNotification(notif)
	if err != nil {
		t.Fatalf("no esperaba error al enviar notificación: %v", err)
	}

	// Caso 2: Notificación con campos vacíos
	invalidNotif := &domain.Notification{
		UserID:  1,
		Email:   "",
		Message: "",
	}

	err = service.SendNotification(invalidNotif)
	if err == nil {
		t.Error("esperaba un error al notificar con datos vacíos, pero obtuve nil")
	}
}