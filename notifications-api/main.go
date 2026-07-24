package main

import (
	"log"
	"os"
	"notifications-api/internal/infrastructure/http"
	"notifications-api/internal/usecases"
	"github.com/gin-gonic/gin"
)

func main() {
	notifService := usecases.NewNotificationService()
	notifHandler := http.NewNotificationHandler(notifService)

	router := gin.New()
	router.Use(gin.LoggerWithWriter(gin.DefaultWriter, "/status", "/api/status", "/"))
	router.Use(gin.Recovery())
	router.SetTrustedProxies([]string{"127.0.0.1"})
	
	notifHandler.RegisterRoutes(router)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8084"
	}

	log.Printf("[notifications-api] Servidor arrancando en el puerto %s...", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Error al arrancar el servidor HTTP: %v", err)
	}
}