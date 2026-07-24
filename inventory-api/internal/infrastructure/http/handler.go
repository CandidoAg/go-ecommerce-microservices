package http

import (
	"net/http"
	"strconv"

	"inventory-api/internal/infrastructure/http/middleware"
	"inventory-api/internal/usecases"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type APIError struct {
	Error string `json:"error" example:"mensaje descriptivo del error"`
}

type InventoryHandler struct {
	invService *usecases.InventoryService
}

func NewInventoryHandler(invService *usecases.InventoryService) *InventoryHandler {
	return &InventoryHandler{invService: invService}
}

func (h *InventoryHandler) RegisterRoutes(r *gin.Engine) {
	// Logger Estructurado Global
	r.Use(middleware.StructuredLoggerMiddleware("inventory-service"))

	r.GET("/status", h.Status)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := r.Group("/products")
	api.Use(middleware.InternalSecurityMiddleware())
	api.Use(middleware.ZeroTrustAuthMiddleware())
	{
		api.POST("", h.CreateProduct)
		api.GET("", h.ListProducts)
		api.GET("/:id", h.GetProductByID)
		api.POST("/:id/deduct", h.DeductStock)
	}
}

func (h *InventoryHandler) Status(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "UP"})
}

type CreateProductRequest struct {
	Name  string  `json:"name" binding:"required,min=2,max=100" example:"Laptop Gamer"`
	Stock int     `json:"stock" binding:"required,min=0" example:"10"`
	Price float64 `json:"price" binding:"required,gt=0" example:"1200.50"`
}

// CreateProduct
// @Summary Crear un nuevo producto
// @Description Da de alta un nuevo producto en el inventario con su stock y precio
// @Tags products
// @Accept json
// @Produce json
// @Param product body CreateProductRequest true "Datos del producto"
// @Success 201 {object} domain.Product
// @Failure 400 {object} APIError
// @Router /products [post]
func (h *InventoryHandler) CreateProduct(c *gin.Context) {
	var req CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	product, err := h.invService.CreateProduct(req.Name, req.Stock, req.Price)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, product)
}

// ListProducts
// @Summary Listar productos
// @Description Devuelve el catálogo completo de productos en el inventario
// @Tags products
// @Produce json
// @Success 200 {array} domain.Product
// @Failure 500 {object} APIError
// @Router /products [get]
func (h *InventoryHandler) ListProducts(c *gin.Context) {
	products, err := h.invService.ListProducts()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, products)
}

// GetProductByID
// @Summary Obtener producto por ID
// @Description Consulta los detalles y stock actual de un producto mediante su ID
// @Tags products
// @Produce json
// @Param id path int true "ID del producto"
// @Success 200 {object} domain.Product
// @Failure 400 {object} APIError
// @Failure 404 {object} APIError
// @Failure 500 {object} APIError
// @Router /products/{id} [get]
func (h *InventoryHandler) GetProductByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	product, err := h.invService.GetProduct(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if product == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Producto no encontrado"})
		return
	}

	c.JSON(http.StatusOK, product)
}

type DeductRequest struct {
	Quantity int `json:"quantity" binding:"required,min=1,max=1000" example:"2"`
}

// DeductStock
// @Summary Descontar stock de un producto
// @Description Reduce la cantidad disponible en el inventario para un producto dado
// @Tags products
// @Accept json
// @Produce json
// @Param id path int true "ID del producto"
// @Param request body DeductRequest true "Cantidad a descontar"
// @Success 200 {object} domain.Product
// @Failure 400 {object} APIError
// @Router /products/{id}/deduct [post]
func (h *InventoryHandler) DeductStock(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	var req DeductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.invService.DeductStock(id, req.Quantity); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Stock actualizado correctamente"})
}