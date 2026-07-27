package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func InternalAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		internalSecret := c.GetHeader("X-Internal-Service-Secret")
		
		expectedSecret := "secreto-super-seguro-entre-microservicios"

		if internalSecret != expectedSecret {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "Acceso interno denegado: Secreto de microservicio ausente o inválido",
			})
			return
		}

		c.Next()
	}
}