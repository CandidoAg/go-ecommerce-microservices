package main

import (
	"log"
	"os"
	httpAdapter "orders-api/internal/infrastructure/http"
	"orders-api/internal/infrastructure/persistence"
	"orders-api/internal/usecases"
	_ "orders-api/docs"
	"github.com/gin-gonic/gin"
)

func main() {
	dbPath := "./data/orders.db"

	// 1. Persistencia
	sqliteRepo, err := persistence.NewSQLiteOrderRepository(dbPath)
	if err != nil {
		log.Fatalf("Error crítico al iniciar SQLite de órdenes: %v", err)
	}

	// 2. Cliente HTTP para comunicarse con users (8082), inventory (8083) y notifications (8084)
	httpClient := httpAdapter.NewHttpClient(
		"http://users-service:8082",
		"http://inventory-service:8083",
		"http://notifications-service:8084",
	)

	// 3. Caso de uso y handler
	orderService := usecases.NewOrderService(sqliteRepo, httpClient)
	orderHandler := httpAdapter.NewOrderHandler(orderService)

	// 4. Servidor web Gin
	router := gin.New()
	router.Use(gin.LoggerWithWriter(gin.DefaultWriter, "/status", "/api/status", "/"))
	router.Use(gin.Recovery())
	router.SetTrustedProxies([]string{"127.0.0.1"})

	orderHandler.RegisterRoutes(router)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	log.Printf("[orders-api] Servidor arrancando en el puerto %s...", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Error al arrancar el servidor HTTP: %v", err)
	}
}