package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// InternalSecurityMiddleware valida el secreto del Gateway y gestiona el Request ID
func InternalSecurityMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. Validar Trazabilidad (Request ID)
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = uuid.New().String()
		}
		c.Set("X-Request-ID", requestID)
		c.Writer.Header().Set("X-Request-ID", requestID)

		// 2. Blindaje Zero Trust: Verificar que la petición viene del API Gateway
		// (Opcional en desarrollo local si quieres probar algo directo, pero obligatorio para seguridad)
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