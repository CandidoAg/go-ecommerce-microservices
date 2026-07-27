package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"notifications-api/internal/infrastructure/http/middleware"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestInternalAuthMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Caso Fallido: Sin secreto interno o incorrecto
	rFail := gin.New()
	rFail.Use(middleware.InternalAuthMiddleware())
	rFail.GET("/test", func(c *gin.Context) { c.Status(http.StatusOK) })

	wFail := httptest.NewRecorder()
	reqFail, _ := http.NewRequest("GET", "/test", nil)
	reqFail.Header.Set("X-Internal-Service-Secret", "secreto-incorrecto")
	rFail.ServeHTTP(wFail, reqFail)
	assert.Equal(t, http.StatusForbidden, wFail.Code)

	// Caso Éxito: Con secreto interno correcto
	rSuccess := gin.New()
	rSuccess.Use(middleware.InternalAuthMiddleware())
	rSuccess.GET("/test", func(c *gin.Context) { c.Status(http.StatusOK) })

	wSuccess := httptest.NewRecorder()
	reqSuccess, _ := http.NewRequest("GET", "/test", nil)
	reqSuccess.Header.Set("X-Internal-Service-Secret", "secreto-super-seguro-entre-microservicios")
	rSuccess.ServeHTTP(wSuccess, reqSuccess)
	assert.Equal(t, http.StatusOK, wSuccess.Code)
}