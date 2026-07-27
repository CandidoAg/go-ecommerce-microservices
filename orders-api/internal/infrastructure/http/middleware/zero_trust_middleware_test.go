package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"orders-api/internal/infrastructure/http/middleware"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestZeroTrustAuthMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Fallo por Gateway Secret incorrecto
	r1 := gin.New()
	r1.Use(middleware.ZeroTrustAuthMiddleware())
	r1.GET("/test", func(c *gin.Context) { c.Status(http.StatusOK) })

	w1 := httptest.NewRecorder()
	req1, _ := http.NewRequest("GET", "/test", nil)
	r1.ServeHTTP(w1, req1)
	assert.Equal(t, http.StatusForbidden, w1.Code)

	// Fallo por User ID ausente
	r2 := gin.New()
	r2.Use(middleware.ZeroTrustAuthMiddleware())
	r2.GET("/test", func(c *gin.Context) { c.Status(http.StatusOK) })

	w2 := httptest.NewRecorder()
	req2, _ := http.NewRequest("GET", "/test", nil)
	req2.Header.Set("X-Gateway-Secret", "secreto-interno-entre-gateway-y-microservicios")
	r2.ServeHTTP(w2, req2)
	assert.Equal(t, http.StatusUnauthorized, w2.Code)

	// Éxito
	r3 := gin.New()
	r3.Use(middleware.ZeroTrustAuthMiddleware())
	r3.GET("/test", func(c *gin.Context) { c.Status(http.StatusOK) })

	w3 := httptest.NewRecorder()
	req3, _ := http.NewRequest("GET", "/test", nil)
	req3.Header.Set("X-Gateway-Secret", "secreto-interno-entre-gateway-y-microservicios")
	req3.Header.Set("X-User-ID", "1")
	req3.Header.Set("X-User-Role", "admin")
	r3.ServeHTTP(w3, req3)
	assert.Equal(t, http.StatusOK, w3.Code)
}