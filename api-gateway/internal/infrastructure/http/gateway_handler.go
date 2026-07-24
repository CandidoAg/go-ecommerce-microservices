package http

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type GatewayHandler struct {
	swaggerTargets map[string]string
	serviceUrls    map[string]string
}

func NewGatewayHandler() *GatewayHandler {
	return &GatewayHandler{
		swaggerTargets: map[string]string{
			"orders":    "http://orders-service:8081/swagger/doc.json",
			"users":     "http://users-service:8082/swagger/doc.json",
			"inventory": "http://inventory-service:8083/swagger/doc.json",
		},
		serviceUrls: map[string]string{
			"orders":   "http://orders-service:8081",
			"users":    "http://users-service:8082",
			"products": "http://inventory-service:8083",
		},
	}
}

func (h *GatewayHandler) GenerateTestToken(c *gin.Context) {
	// 1. Leer las credenciales enviadas en el body (ej. email)
	var loginReq struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&loginReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Formato de petición inválido"})
		return
	}

	// 2. Preparar la petición interna al microservicio de usuarios para listar y buscar el ID
	reqUsers, err := http.NewRequest("GET", h.serviceUrls["users"]+"/users", nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al preparar petición interna"})
		return
	}

	// Propagar el secreto interno, el rol de admin y un ID de sistema para pasar el ZeroTrustAuthMiddleware
	reqUsers.Header.Set("X-Gateway-Secret", "secreto-interno-entre-gateway-y-microservicios")
	reqUsers.Header.Set("X-User-Role", "admin")
	reqUsers.Header.Set("X-User-ID", "0")
	
	client := &http.Client{}
	resp, err := client.Do(reqUsers)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo conectar con el servicio de usuarios"})
		return
	}
	defer resp.Body.Close()

	var users []struct {
		ID    int64  `json:"id"`
		Email string `json:"email"`
		Name  string `json:"name"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&users); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al procesar la respuesta de usuarios"})
		return
	}

	// 3. Buscar el usuario por email en la lista obtenida
	var realUserID int64 = 0
	for _, u := range users {
		if u.Email == loginReq.Email {
			realUserID = u.ID
			break
		}
	}

	if realUserID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuario no encontrado o credenciales inválidas"})
		return
	}

	// 4. Generar el token JWT con el ID real encontrado dinámicamente
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": realUserID,
		"role":    "customer",
		"exp":     time.Now().Add(time.Hour * 24).Unix(),
	})

	tokenString, err := token.SignedString(JwtSecret)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al generar el token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token":      tokenString,
		"token_type": "Bearer",
		"user_id":    realUserID,
	})
}

func (h *GatewayHandler) RegisterRoutes(router *gin.Engine) {
    // 0. Logger Estructurado Global
    router.Use(StructuredLoggerMiddleware("api-gateway"))

    // 1. Middleware Global de Trazabilidad (Request ID)
    router.Use(RequestIDMiddleware())

    // 2. Middleware de Security Headers
    router.Use(func(c *gin.Context) {
        c.Writer.Header().Set("X-Frame-Options", "DENY")
        c.Writer.Header().Set("X-Content-Type-Options", "nosniff")
        c.Writer.Header().Set("X-XSS-Protection", "1; mode=block")
        c.Writer.Header().Set("Content-Security-Policy", "default-src 'self' 'unsafe-inline' 'unsafe-eval' https: data:")
        c.Next()
    })

    // 3. Middleware de Rate Limiting
    limiter := NewRateLimiter(10.0, 20)
    router.Use(limiter.Middleware())

    // CORS
    router.Use(func(c *gin.Context) {
        c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
        c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
        c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With, X-Request-ID")
        c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")
        if c.Request.Method == "OPTIONS" {
            c.AbortWithStatus(204)
            return
        }
        c.Next()
    })

    // --- RUTAS PÚBLICAS ---
    router.GET("/", h.Welcome)
    router.POST("/auth/login", h.GenerateTestToken)

    // --- SWAGGER PERSONALIZADO ---
    router.GET("/swagger", func(c *gin.Context) {
        c.File("templates/swagger.html")
    })
    router.GET("/api/swagger/merged-doc.json", h.GetMergedSwagger)
    router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler, ginSwagger.URL("/api/swagger/merged-doc.json")))

    // --- RUTAS PROTEGIDAS ---
    protected := router.Group("/")
    protected.Use(JWTMiddleware())
    {
        protected.Any("/orders/*any", h.ReverseProxy)
        protected.Any("/orders", h.ReverseProxy)
        protected.Any("/users/*any", h.ReverseProxy)
        protected.Any("/users", h.ReverseProxy)
        protected.Any("/products/*any", h.ReverseProxy)
        protected.Any("/products", h.ReverseProxy)
    }
}

func (h *GatewayHandler) Welcome(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message":     "Bienvenido al E-commerce API Gateway",
		"swagger_hub": "http://localhost:8000/swagger",
	})
}

func (h *GatewayHandler) ReverseProxy(c *gin.Context) {
	path := c.Request.URL.Path
	segments := strings.Split(strings.TrimPrefix(path, "/"), "/")
	if len(segments) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Ruta no encontrada"})
		return
	}

	serviceName := segments[0]
	targetBase, exists := h.serviceUrls[serviceName]
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "Servicio no encontrado en el proxy"})
		return
	}

	targetURL := targetBase + c.Request.URL.Path
	if c.Request.URL.RawQuery != "" {
		targetURL += "?" + c.Request.URL.RawQuery
	}

	req, err := http.NewRequest(c.Request.Method, targetURL, c.Request.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al crear la petición del proxy"})
		return
	}

	// 1. Copiar cabeceras limpias del cliente
	for key, values := range c.Request.Header {
		for _, value := range values {
			req.Header.Add(key, value)
		}
	}

	// 2. PROPAGACIÓN SEGURA Y TRAZABILIDAD (Zero Trust & Observabilidad):
	if userID, exists := c.Get("user_id"); exists {
		req.Header.Set("X-User-ID", fmt.Sprintf("%v", userID))
	}
	if role, exists := c.Get("user_role"); exists {
		req.Header.Set("X-User-Role", fmt.Sprintf("%v", role))
	}
	
	// Asegurar que el Request ID generado/capturado viaje al microservicio interno
	if reqID, exists := c.Get("X-Request-ID"); exists {
		req.Header.Set("X-Request-ID", fmt.Sprintf("%v", reqID))
	}

	// Secreto compartido interno
	req.Header.Set("X-Gateway-Secret", "secreto-interno-entre-gateway-y-microservicios")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "No se pudo comunicar con el microservicio"})
		return
	}
	defer resp.Body.Close()

	for key, values := range resp.Header {
		for _, value := range values {
			c.Writer.Header().Add(key, value)
		}
	}
	c.Status(resp.StatusCode)
	io.Copy(c.Writer, resp.Body)
}

func (h *GatewayHandler) GetMergedSwagger(c *gin.Context) {
	// ... (Tu lógica existente de swagger se mantiene intacta)
	merged := map[string]interface{}{
		"swagger": "2.0",
		"info": map[string]interface{}{
			"title":       "E-commerce Global API Gateway",
			"description": "Documentación unificada de todos los microservicios",
			"version":     "1.0.0",
		},
		"host":        "localhost:8000",
		"paths":       make(map[string]interface{}),
		"definitions": make(map[string]interface{}),
		"securityDefinitions": map[string]interface{}{
			"BearerAuth": map[string]interface{}{
				"type":        "apiKey",
				"name":        "Authorization",
				"in":          "header",
				"description": "Introduce el token. Ejemplo: Bearer <tu_token>",
			},
		},
		"security": []map[string][]string{
			{"BearerAuth": {}},
		},
	}

	paths := merged["paths"].(map[string]interface{})
	definitions := merged["definitions"].(map[string]interface{})

	paths["/auth/login"] = map[string]interface{}{
		"post": map[string]interface{}{
			"tags":        []string{"auth"},
			"summary":     "Iniciar sesión y obtener token JWT",
			"description": "Simula el login empresarial devolviendo un JWT firmado con los datos del usuario",
			"consumes":    []string{"application/json"},
			"produces":    []string{"application/json"},
			"parameters": []map[string]interface{}{
				{
					"in":          "body",
					"name":        "body",
					"description": "Credenciales de usuario",
					"required":    true,
					"schema": map[string]interface{}{
						"type": "object",
						"properties": map[string]interface{}{
							"email": map[string]interface{}{
								"type":    "string",
								"example": "admin@ecommerce.com",
							},
							"password": map[string]interface{}{
								"type":    "string",
								"example": "123456",
							},
						},
					},
				},
			},
			"responses": map[string]interface{}{
				"200": map[string]interface{}{
					"description": "Login exitoso, retorna el Bearer Token",
				},
			},
		},
	}

	for _, targetURL := range h.swaggerTargets {
		resp, err := http.Get(targetURL)
		if err != nil {
			continue
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			continue
		}

		var doc map[string]interface{}
		if err := json.Unmarshal(body, &doc); err != nil {
			continue
		}

		if p, ok := doc["paths"].(map[string]interface{}); ok {
			for pathKey, pathVal := range p {
				paths[pathKey] = pathVal
			}
		}

		if d, ok := doc["definitions"].(map[string]interface{}); ok {
			for defKey, defVal := range d {
				definitions[defKey] = defVal
			}
		}
	}

	c.JSON(http.StatusOK, merged)
}