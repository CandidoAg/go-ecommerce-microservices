package http

import (
	"net/http"
	"strconv"

	_ "users-api/internal/domain"
	"users-api/internal/infrastructure/http/middleware"
	"users-api/internal/usecases"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type APIError struct {
	Error string `json:"error" example:"mensaje descriptivo del error"`
}

type UserHandler struct {
	userService *usecases.UserService
}

func NewUserHandler(userService *usecases.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

func (h *UserHandler) RegisterRoutes(r *gin.Engine) {
	// Logger Estructurado Global
	r.Use(middleware.StructuredLoggerMiddleware("users-service"))
	
	r.GET("/status", h.Status)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := r.Group("/users")
	api.Use(middleware.InternalSecurityMiddleware())
	api.Use(middleware.ZeroTrustAuthMiddleware())
	{
		api.POST("", h.CreateUser)
		api.GET("/:id", h.GetUserByID)
		api.GET("", h.ListUsers)
	}
}

func (h *UserHandler) Status(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "UP"})
}

type CreateUserRequest struct {
	Name  string `json:"name" binding:"required,min=2,max=50" example:"Juan Pérez"`
	Email string `json:"email" binding:"required,email" example:"juan@correo.com"`
}

// CreateUser
// @Summary Crear un nuevo usuario
// @Description Registra un usuario nuevo en el sistema
// @Tags users
// @Accept json
// @Produce json
// @Param user body CreateUserRequest true "Datos del usuario a crear"
// @Success 201 {object} domain.User
// @Failure 400 {object} APIError
// @Router /users [post]
func (h *UserHandler) CreateUser(c *gin.Context) {
	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := h.userService.RegisterUser(req.Name, req.Email)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, user)
}

// GetUserByID
// @Summary Obtener usuario por ID
// @Description Busca un usuario específico mediante su ID único
// @Tags users
// @Produce json
// @Param id path int true "ID del usuario"
// @Success 200 {object} domain.User
// @Failure 400 {object} APIError
// @Failure 404 {object} APIError
// @Failure 500 {object} APIError
// @Router /users/{id} [get]
func (h *UserHandler) GetUserByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID de usuario inválido"})
		return
	}

	user, err := h.userService.GetUser(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if user == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Usuario no encontrado"})
		return
	}

	c.JSON(http.StatusOK, user)
}

// ListUsers
// @Summary Listar todos los usuarios
// @Description Devuelve una lista con todos los usuarios registrados
// @Tags users
// @Produce json
// @Success 200 {array} domain.User
// @Failure 500 {object} APIError
// @Router /users [get]
func (h *UserHandler) ListUsers(c *gin.Context) {
	users, err := h.userService.ListUsers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, users)
}