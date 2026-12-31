package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

var increaseLoginAttempts = redis.NewScript(`
local attempts = redis.call("INCR", KEYS[1])
if attempts == 1 then redis.call("EXPIRE", KEYS[1], ARGV[1])
end
return attempts
`)

func loginLimit(client *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := "mini-airbnb:login:" + c.ClientIP()

		attempts, err := increaseLoginAttempts.Run(
			c.Request.Context(), client, []string{key}, 60).Int64()

		if err != nil {
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"error": "Service is not available"})
			return
		}

		if attempts > 5 {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "too many login attempts"})
			return
		}

		c.Next()
	}
}
