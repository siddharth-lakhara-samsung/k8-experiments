package routes

import (
	"bike-service/controller"

	"github.com/gin-gonic/gin"
)

// initialise gin router
func SetupRouter() *gin.Engine {
	r := gin.Default()

	// add route for /ping
	// add the handler in controller
	r.GET("/ping", controller.Ping)

	return r
}
