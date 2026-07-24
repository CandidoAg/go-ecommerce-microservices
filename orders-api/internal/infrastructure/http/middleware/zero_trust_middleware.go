package middleware

import (
	"net/http"
	"github.com/gin-gonic/gin"
)

func ZeroTrustAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. Opcional: Validar el secreto del Gateway para asegurar que viene del proxy oficial
		gatewaySecret := c.GetHeader("X-Gateway-Secret")
		if gatewaySecret != "secreto-interno-entre-gateway-y-microservicios" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "Acceso denegado: La petición debe pasar obligatoriamente por el API Gateway",
			})
			return
		}

		// 2. Extraer la identidad propagada de forma segura por el Gateway
		userID := c.GetHeader("X-User-ID")
		userRole := c.GetHeader("X-User-Role")

		if userID == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Contexto de usuario ausente en el microservicio",
			})
			return
		}

		// 3. Inyectar en el contexto de Gin del microservicio para que los handlers los usen
		c.Set("user_id", userID)
		c.Set("user_role", userRole)

		c.Next()
	}
}