package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func InternalSecurityMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = uuid.New().String()
		}
		c.Set("X-Request-ID", requestID)
		c.Writer.Header().Set("X-Request-ID", requestID)

		gatewaySecret := c.GetHeader("X-Gateway-Secret")
		if gatewaySecret != "secreto-interno-entre-gateway-y-microservicios" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "Acceso denegado: origen no autorizado o bypass del API Gateway detectado",
			})
			return
		}

		c.Next()
	}
}