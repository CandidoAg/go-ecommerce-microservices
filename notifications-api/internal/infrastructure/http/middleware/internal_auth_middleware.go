package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// InternalAuthMiddleware protege los endpoints que solo deben ser consumidos 
// por otros microservicios de confianza (como orders-api), bloqueando el acceso externo.
func InternalAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Validamos el secreto interno compartido exclusivamente entre contenedores de la red Docker
		internalSecret := c.GetHeader("X-Internal-Service-Secret")
		
		// Este secreto debe ser una clave robusta configurada en las variables de entorno o fija para el entorno local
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