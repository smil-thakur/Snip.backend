// Package httputil provides shared JSON response helpers so every handler
// returns a consistent envelope shape.
package httputil

import "github.com/gin-gonic/gin"

// OK sends a 2xx response with the given data under "data".
func OK(c *gin.Context, status int, data any) {
	c.JSON(status, gin.H{"data": data})
}

// Error sends an error response with the given status and message under
// "error".
func Error(c *gin.Context, status int, message string) {
	c.AbortWithStatusJSON(status, gin.H{"error": message})
}
