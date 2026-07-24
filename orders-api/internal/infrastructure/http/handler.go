package http

import (
	"net/http"
	"strconv"

	"orders-api/internal/domain"
	"orders-api/internal/infrastructure/http/middleware"
	"orders-api/internal/usecases"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type APIError struct {
	Error string `json:"error" example:"mensaje descriptivo del error"`
}

type OrderHandler struct {
	orderService *usecases.OrderService
}

func NewOrderHandler(orderService *usecases.OrderService) *OrderHandler {
	return &OrderHandler{orderService: orderService}
}

func (h *OrderHandler) RegisterRoutes(r *gin.Engine) {
	// Logger Estructurado Global
	r.Use(middleware.StructuredLoggerMiddleware("orders-service"))

	r.GET("/status", h.Status)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := r.Group("/orders")
	api.Use(middleware.InternalSecurityMiddleware())
	api.Use(middleware.ZeroTrustAuthMiddleware())
	{
		api.POST("", h.CreateOrder)
		api.GET("", h.ListOrders)
		api.GET("/:id", h.GetOrderByID)
	}
}

func (h *OrderHandler) Status(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "UP"})
}

type CreateOrderRequest struct {
	UserID int64              `json:"user_id" binding:"required,min=1" example:"1"`
	Items  []domain.OrderItem `json:"items" binding:"required,min=1,dive"`
}

// CreateOrder
// @Summary Crear un nuevo pedido
// @Description Registra un pedido asociándolo a un usuario y una lista de items
// @Tags orders
// @Accept json
// @Produce json
// @Param order body CreateOrderRequest true "Datos de la orden a crear"
// @Success 201 {object} domain.Order
// @Failure 400 {object} APIError
// @Router /orders [post]
func (h *OrderHandler) CreateOrder(c *gin.Context) {
	var req CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	order, err := h.orderService.CreateOrder(req.UserID, req.Items)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, order)
}

// ListOrders
// @Summary Listar todos los pedidos
// @Description Devuelve una lista con todas las órdenes registradas en el sistema
// @Tags orders
// @Produce json
// @Success 200 {array} domain.Order
// @Failure 500 {object} APIError
// @Router /orders [get]
func (h *OrderHandler) ListOrders(c *gin.Context) {
	orders, err := h.orderService.ListOrders()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, orders)
}

// GetOrderByID
// @Summary Obtener pedido por ID
// @Description Busca una orden específica mediante su identificador único
// @Tags orders
// @Produce json
// @Param id path int true "ID del pedido"
// @Success 200 {object} domain.Order
// @Failure 400 {object} APIError
// @Failure 404 {object} APIError
// @Failure 500 {object} APIError
// @Router /orders/{id} [get]
func (h *OrderHandler) GetOrderByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	order, err := h.orderService.GetOrder(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if order == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Pedido no encontrado"})
		return
	}

	c.JSON(http.StatusOK, order)
}