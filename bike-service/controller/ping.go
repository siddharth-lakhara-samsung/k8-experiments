package controller

import "github.com/gin-gonic/gin"

// add handler for /ping route handler
// it returns a string pong
func Ping(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "pong",
	})
}
