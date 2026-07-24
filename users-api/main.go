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
	// 1. Definir la ruta del fichero SQLite (se guardará en ./data/users.db)
	dbPath := "./data/users.db"

	// 2. Inicializar Adaptador de Persistencia (SQLite)
	sqliteRepo, err := persistence.NewSQLiteRepository(dbPath)
	if err != nil {
		log.Fatalf("Error crítico al iniciar SQLite: %v", err)
	}

	// 3. Inicializar Caso de Uso (Lógica de negocio)
	userService := usecases.NewUserService(sqliteRepo)

	// 4. Inicializar Adaptador HTTP (Gin)
	userHandler := http.NewUserHandler(userService)

	// 5. Configurar el servidor web
	router := gin.New()
	router.Use(gin.LoggerWithWriter(gin.DefaultWriter, "/status", "/api/status", "/"))
	router.Use(gin.Recovery())
	router.SetTrustedProxies([]string{"127.0.0.1"})

	// Registrar las rutas
	userHandler.RegisterRoutes(router)

	// 6. Obtener el puerto (por defecto 8082 o el que le inyecte nuestro script run-all)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8082"
	}

	log.Printf("[users-api] Servidor arrancando en el puerto %s...", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Error al arrancar el servidor HTTP: %v", err)
	}
}