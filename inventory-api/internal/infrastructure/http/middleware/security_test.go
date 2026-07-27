package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"inventory-api/internal/infrastructure/http/middleware"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestInternalSecurityMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Caso Fallido: Sin Gateway Secret válido
	rFail := gin.New()
	rFail.Use(middleware.InternalSecurityMiddleware())
	rFail.GET("/test", func(c *gin.Context) { c.Status(http.StatusOK) })

	wFail := httptest.NewRecorder()
	reqFail, _ := http.NewRequest("GET", "/test", nil)
	rFail.ServeHTTP(wFail, reqFail)
	assert.Equal(t, http.StatusForbidden, wFail.Code)

	// Caso Éxito: Con secreto válido y generación automática de Request ID
	rSuccess := gin.New()
	rSuccess.Use(middleware.InternalSecurityMiddleware())
	rSuccess.GET("/test", func(c *gin.Context) { c.Status(http.StatusOK) })

	wSuccess := httptest.NewRecorder()
	reqSuccess, _ := http.NewRequest("GET", "/test", nil)
	reqSuccess.Header.Set("X-Gateway-Secret", "secreto-interno-entre-gateway-y-microservicios")
	rSuccess.ServeHTTP(wSuccess, reqSuccess)
	assert.Equal(t, http.StatusOK, wSuccess.Code)
	assert.NotEmpty(t, wSuccess.Header().Get("X-Request-ID"))
}