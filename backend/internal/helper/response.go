package helper

import "github.com/gin-gonic/gin"

func Success(c *gin.Context, status int, data any) {
	// Format response sukses agar konsisten di semua endpoint.
	c.JSON(status, gin.H{
		"success": true,
		"data":    data,
	})
}

func Error(c *gin.Context, status int, message string) {
	// Format response error agar mudah diproses oleh client.
	c.JSON(status, gin.H{
		"success": false,
		"error":   message,
	})
}
