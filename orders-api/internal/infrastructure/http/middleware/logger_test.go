package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"orders-api/internal/infrastructure/http/middleware"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestStructuredLoggerMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	r.Use(middleware.StructuredLoggerMiddleware("orders-service"))

	r.GET("/test", func(c *gin.Context) {
		c.Set("X-Request-ID", "req-uuid")
		c.Set("user_id", "1")
		c.Status(http.StatusOK)
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test?query=1", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}