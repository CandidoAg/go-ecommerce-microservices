package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"notifications-api/internal/infrastructure/http/middleware"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestStructuredLoggerMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	r.Use(middleware.StructuredLoggerMiddleware("notifications-service"))

	r.GET("/ping", func(c *gin.Context) {
		c.Set("X-Request-ID", "req-123")
		c.Set("user_id", "user-99")
		c.String(http.StatusOK, "pong")
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/ping?debug=true", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}