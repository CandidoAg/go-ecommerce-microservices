package middleware

import (
	"encoding/json"
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

type LogEntry struct {
	Timestamp   string `json:"timestamp"`
	ServiceName string `json:"service_name"`
	RequestID   string `json:"request_id"`
	UserID      string `json:"user_id,omitempty"`
	Method      string `json:"method"`
	Path        string `json:"path"`
	Status      int    `json:"status"`
	LatencyMs   int64  `json:"latency_ms"`
	ClientIP    string `json:"client_ip"`
}

// StructuredLoggerMiddleware emite logs en formato JSON estructurado con el nombre del servicio, la traza y el usuario.
func StructuredLoggerMiddleware(serviceName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		rawQuery := c.Request.URL.RawQuery
		if rawQuery != "" {
			path = path + "?" + rawQuery
		}

		// Continuar con el ciclo de la petición
		c.Next()

		// Recopilar métricas post-petición
		latency := time.Since(start).Milliseconds()
		status := c.Writer.Status()
		clientIP := c.ClientIP()

		// Extraer el Request ID inyectado por los middlewares previos
		requestID := c.GetString("X-Request-ID")
		if requestID == "" {
			requestID = c.GetHeader("X-Request-ID")
		}

		// Extraer el User ID si el usuario está autenticado
		userID := c.GetString("user_id")

		entry := LogEntry{
			Timestamp:   time.Now().UTC().Format(time.RFC3339),
			ServiceName: serviceName,
			RequestID:   requestID,
			UserID:      userID,
			Method:      c.Request.Method,
			Path:        path,
			Status:      status,
			LatencyMs:   latency,
			ClientIP:    clientIP,
		}

		// Volcar a JSON plano en stdout para que Docker/Loki lo recoja
		jsonBytes, err := json.Marshal(entry)
		if err == nil {
			log.Println(string(jsonBytes))
		}
	}
}