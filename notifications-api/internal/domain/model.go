package domain

type Notification struct {
    UserID  int64  `json:"user_id" binding:"required,min=1"`
    Email   string `json:"email" binding:"required,email"`
    Message string `json:"message" binding:"required,min=5,max=500"`
}

// NotificationService interface (por si en el futuro queremos cambiar cómo se envían)
type Notifier interface {
	Send(notification *Notification) error
}