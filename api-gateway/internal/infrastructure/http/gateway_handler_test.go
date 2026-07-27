package http

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestWelcomeHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewGatewayHandler()

	r.GET("/", h.Welcome)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Contains(t, response["message"], "Bienvenido al E-commerce API Gateway")
}

func TestReverseProxyServiceNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewGatewayHandler()

	r.Any("/unknown/*any", h.ReverseProxy)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/unknown/test", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestReverseProxyValidServiceMapping(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewGatewayHandler()

	r.Any("/api/users/*any", h.ReverseProxy)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/users/health", nil)
	r.ServeHTTP(w, req)

	assert.True(t, w.Code >= 500 || w.Code == 404)
}

func TestGenerateTestToken_InvalidBody(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewGatewayHandler()

	r.POST("/auth/login", h.GenerateTestToken)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/auth/login", bytes.NewBuffer([]byte("invalid-json")))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestGenerateTestToken_UserNotFoundOrError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewGatewayHandler()

	r.POST("/auth/login", h.GenerateTestToken)

	payload := map[string]string{"email": "noexistent@test.com"}
	jsonBody, _ := json.Marshal(payload)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/auth/login", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.True(t, w.Code >= 400)
}

func TestGetMergedSwagger(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewGatewayHandler()

	r.GET("/api/swagger/merged-doc.json", h.GetMergedSwagger)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/swagger/merged-doc.json", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestRegisterRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewGatewayHandler()

	h.RegisterRoutes(r)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestGenerateTestToken_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// 1. Crear servidor mock para simular la respuesta de users-api
	mockUsersServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "GET", r.Method)
		assert.Equal(t, "secreto-interno-entre-gateway-y-microservicios", r.Header.Get("X-Gateway-Secret"))
		
		users := []struct {
			ID    int64  `json:"id"`
			Email string `json:"email"`
			Name  string `json:"name"`
		}{
			{ID: 1, Email: "admin@ecommerce.com", Name: "Admin"},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(users)
	}))
	defer mockUsersServer.Close()

	r := gin.New()
	h := NewGatewayHandler()
	
	// Redirigir el mapa interno del handler hacia la URL del mock server
	h.serviceUrls["users"] = mockUsersServer.URL

	r.POST("/auth/login", h.GenerateTestToken)

	payload := map[string]string{
		"email":    "admin@ecommerce.com",
		"password": "123456",
	}
	jsonBody, _ := json.Marshal(payload)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/auth/login", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Contains(t, response, "token")
	assert.Equal(t, float64(1), response["user_id"])
}

func TestReverseProxy_BadGatewayOrError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewGatewayHandler()

	// Apuntar un servicio válido a una URL que no existe o va a rechazar la conexión
	h.serviceUrls["orders"] = "http://localhost:12345"

	r.Any("/orders/*any", h.ReverseProxy)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/orders/1", nil)
	r.ServeHTTP(w, req)

	// Debe capturar el error de red y devolver Bad Gateway (502)
	assert.Equal(t, http.StatusBadGateway, w.Code)
}

func TestGetMergedSwagger_WithMockTargets(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Crear servidores mock que devuelvan JSONs de Swagger válidos para cada microservicio
	mockSwagger := []byte(`{"swagger":"2.0","paths":{"/test-path":{"get":{}}},"definitions":{}}`)

	mockOrders := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(mockSwagger)
	}))
	defer mockOrders.Close()

	mockUsers := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(mockSwagger)
	}))
	defer mockUsers.Close()

	mockInventory := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(mockSwagger)
	}))
	defer mockInventory.Close()

	r := gin.New()
	h := NewGatewayHandler()

	// Redirigir los endpoints de swagger del handler hacia los mocks
	h.swaggerTargets["orders"] = mockOrders.URL + "/swagger/doc.json"
	h.swaggerTargets["users"] = mockUsers.URL + "/swagger/doc.json"
	h.swaggerTargets["inventory"] = mockInventory.URL + "/swagger/doc.json"

	r.GET("/api/swagger/merged-doc.json", h.GetMergedSwagger)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/swagger/merged-doc.json", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}