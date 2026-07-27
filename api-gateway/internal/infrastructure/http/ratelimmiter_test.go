package http

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestRateLimiterMiddleware_Allowed(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	
	limiter := NewRateLimiter(10.0, 5)
	r.Use(limiter.Middleware())
	
	r.GET("/test", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestRateLimiterMiddleware_Exceeded(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	
	// Creamos un limitador sumamente estricto: 1 token de ráfaga y capacidad muy baja
	limiter := NewRateLimiter(0.001, 1)
	r.Use(limiter.Middleware())
	
	r.GET("/test", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	// Primera petición (debería pasar o consumir el token)
	w1 := httptest.NewRecorder()
	req1, _ := http.NewRequest("GET", "/test", nil)
	r.ServeHTTP(w1, req1)

	// Segunda petición inmediata (debería bloquearse por el rate limiter)
	w2 := httptest.NewRecorder()
	req2, _ := http.NewRequest("GET", "/test", nil)
	r.ServeHTTP(w2, req2)

	assert.Equal(t, http.StatusTooManyRequests, w2.Code)
}