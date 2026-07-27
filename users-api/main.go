package main

import (
	"log"
	"os"
	"users-api/internal/infrastructure/http"
	"users-api/internal/infrastructure/persistence"
	"users-api/internal/usecases"
	_ "users-api/docs"
	"github.com/gin-gonic/gin"
)

func main() {
	dbPath := "./data/users.db"

	sqliteRepo, err := persistence.NewSQLiteRepository(dbPath)
	if err != nil {
		log.Fatalf("Error crítico al iniciar SQLite: %v", err)
	}

	userService := usecases.NewUserService(sqliteRepo)

	userHandler := http.NewUserHandler(userService)

	router := gin.New()
	router.Use(gin.LoggerWithWriter(gin.DefaultWriter, "/status", "/api/status", "/"))
	router.Use(gin.Recovery())
	router.SetTrustedProxies([]string{"127.0.0.1"})

	userHandler.RegisterRoutes(router)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8082"
	}

	log.Printf("[users-api] Servidor arrancando en el puerto %s...", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Error al arrancar el servidor HTTP: %v", err)
	}
}