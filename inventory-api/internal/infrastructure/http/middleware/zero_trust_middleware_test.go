package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"inventory-api/internal/infrastructure/http/middleware"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestZeroTrustAuthMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Caso 1: Sin Gateway Secret
	r1 := gin.New()
	r1.Use(middleware.ZeroTrustAuthMiddleware())
	r1.GET("/test", func(c *gin.Context) { c.Status(http.StatusOK) })

	w1 := httptest.NewRecorder()
	req1, _ := http.NewRequest("GET", "/test", nil)
	r1.ServeHTTP(w1, req1)
	assert.Equal(t, http.StatusForbidden, w1.Code)

	// Caso 2: Con Secret pero sin X-User-ID
	r2 := gin.New()
	r2.Use(middleware.ZeroTrustAuthMiddleware())
	r2.GET("/test", func(c *gin.Context) { c.Status(http.StatusOK) })

	w2 := httptest.NewRecorder()
	req2, _ := http.NewRequest("GET", "/test", nil)
	req2.Header.Set("X-Gateway-Secret", "secreto-interno-entre-gateway-y-microservicios")
	r2.ServeHTTP(w2, req2)
	assert.Equal(t, http.StatusUnauthorized, w2.Code)

	// Caso 3: Secret y X-User-ID presentes
	r3 := gin.New()
	r3.Use(middleware.ZeroTrustAuthMiddleware())
	r3.GET("/test", func(c *gin.Context) {
		userID, _ := c.Get("user_id")
		userRole, _ := c.Get("user_role")
		c.JSON(http.StatusOK, gin.H{"uid": userID, "role": userRole})
	})

	w3 := httptest.NewRecorder()
	req3, _ := http.NewRequest("GET", "/test", nil)
	req3.Header.Set("X-Gateway-Secret", "secreto-interno-entre-gateway-y-microservicios")
	req3.Header.Set("X-User-ID", "99")
	req3.Header.Set("X-User-Role", "admin")
	r3.ServeHTTP(w3, req3)
	assert.Equal(t, http.StatusOK, w3.Code)
}