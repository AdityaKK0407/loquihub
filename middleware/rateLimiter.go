package middleware

import (
	"github.com/AdityaKK0407/loquihub/helpers"
	"github.com/gin-gonic/gin"
	"net/http"
)

func RateLimiter(c *gin.Context) {
	ipAddress := c.ClientIP()

	limiter := helpers.GetVisitors(ipAddress)

	if !limiter.Allow() {
		c.AbortWithStatusJSON(http.StatusTooManyRequests, nil)
		return
	}

	c.Next()
}
