package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"inventory-api/internal/infrastructure/http/middleware"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestStructuredLoggerMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	r.Use(middleware.StructuredLoggerMiddleware("test-inventory-service"))

	r.GET("/ping", func(c *gin.Context) {
		c.Set("X-Request-ID", "req-id-123")
		c.Set("user_id", "user-456")
		c.String(http.StatusOK, "pong")
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/ping?param=value", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}