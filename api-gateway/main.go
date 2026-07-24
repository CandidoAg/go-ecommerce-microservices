package main

import (
	"os"

	"api-gateway/internal/infrastructure/http"

	"github.com/gin-gonic/gin"
)

func main() {
	// Configuración segura de Gin
	router := gin.New()
	router.Use(gin.LoggerWithWriter(gin.DefaultWriter, "/api/swagger/proxy", "/"))
	router.Use(gin.Recovery())
	router.SetTrustedProxies([]string{"127.0.0.1"})

	// Inicializar y registrar rutas del Gateway
	gatewayHandler := http.NewGatewayHandler()
	gatewayHandler.RegisterRoutes(router)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}

	router.Run(":" + port)
}