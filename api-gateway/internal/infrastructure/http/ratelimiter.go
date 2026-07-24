package http

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type client struct {
	lastSeen time.Time
	tokens   float64
}

type RateLimiter struct {
	sync.Mutex
	clients map[string]*client
	rate    float64
	burst   int
}

func NewRateLimiter(rate float64, burst int) *RateLimiter {
	rl := &RateLimiter{
		clients: make(map[string]*client),
		rate:    rate,
		burst:   burst,
	}
	
	go func() {
		for {
			time.Sleep(time.Minute)
			rl.Lock()
			for ip, cInfo := range rl.clients {
				if time.Since(cInfo.lastSeen) > 3*time.Minute {
					delete(rl.clients, ip)
				}
			}
			rl.Unlock()
		}
	}()
	return rl
}

func (rl *RateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		rl.Lock()
		v, exists := rl.clients[ip]
		now := time.Now()
		if !exists {
			rl.clients[ip] = &client{tokens: float64(rl.burst), lastSeen: now}
			v = rl.clients[ip]
		}

		elapsed := now.Sub(v.lastSeen).Seconds()
		v.lastSeen = now
		v.tokens += elapsed * rl.rate
		if v.tokens > float64(rl.burst) {
			v.tokens = float64(rl.burst)
		}

		if v.tokens < 1.0 {
			rl.Unlock()
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "Demasiadas peticiones (Rate Limit superado). Inténtelo más tarde.",
			})
			return
		}

		v.tokens--
		rl.Unlock()
		c.Next()
	}
}