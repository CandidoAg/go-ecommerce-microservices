package main

import (
	"log"
	"os"
	"inventory-api/internal/infrastructure/http"
	"inventory-api/internal/infrastructure/persistence"
	"inventory-api/internal/usecases"
	_ "inventory-api/docs"
	
	"github.com/gin-gonic/gin"
)

func main() {
	dbPath := "./data/inventory.db"

	sqliteRepo, err := persistence.NewSQLiteInventoryRepository(dbPath)
	if err != nil {
		log.Fatalf("Error crítico al iniciar SQLite de inventario: %v", err)
	}

	invService := usecases.NewInventoryService(sqliteRepo)
	invHandler := http.NewInventoryHandler(invService)

	router := gin.New()
	router.Use(gin.LoggerWithWriter(gin.DefaultWriter, "/status", "/api/status", "/"))
	router.Use(gin.Recovery())
	router.SetTrustedProxies([]string{"127.0.0.1"})
	
	invHandler.RegisterRoutes(router)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8083"
	}

	log.Printf("[inventory-api] Servidor arrancando en el puerto %s...", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Error al arrancar el servidor HTTP: %v", err)
	}
}