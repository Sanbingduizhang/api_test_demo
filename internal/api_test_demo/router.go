package api_test_demo

import "github.com/gin-gonic/gin"

// NewRouter builds the demo HTTP API.
func NewRouter() *gin.Engine {
	router := gin.Default()
	router.HandleMethodNotAllowed = true
	api := router.Group("/api")
	api.POST("/login", login)
	api.GET("/items", listItems)
	api.GET("/items/:id", getItem)
	api.POST("/quotes", quote)
	api.POST("/items/resolve", resolveItems)
	api.GET("/delay", delay)
	return router
}
