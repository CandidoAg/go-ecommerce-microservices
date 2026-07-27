package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"orders-api/internal/infrastructure/http/middleware"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestInternalSecurityMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Caso Fallido: Sin secreto o incorrecto
	rFail := gin.New()
	rFail.Use(middleware.InternalSecurityMiddleware())
	rFail.GET("/ping", func(c *gin.Context) { c.Status(http.StatusOK) })

	wFail := httptest.NewRecorder()
	reqFail, _ := http.NewRequest("GET", "/ping", nil)
	rFail.ServeHTTP(wFail, reqFail)
	assert.Equal(t, http.StatusForbidden, wFail.Code)

	// Caso Éxito: Con secreto válido
	rSuccess := gin.New()
	rSuccess.Use(middleware.InternalSecurityMiddleware())
	rSuccess.GET("/ping", func(c *gin.Context) { c.Status(http.StatusOK) })

	wSuccess := httptest.NewRecorder()
	reqSuccess, _ := http.NewRequest("GET", "/ping", nil)
	reqSuccess.Header.Set("X-Gateway-Secret", "secreto-interno-entre-gateway-y-microservicios")
	rSuccess.ServeHTTP(wSuccess, reqSuccess)
	assert.Equal(t, http.StatusOK, wSuccess.Code)
	assert.NotEmpty(t, wSuccess.Header().Get("X-Request-ID"))
}