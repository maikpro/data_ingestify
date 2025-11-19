package http

import "github.com/gin-gonic/gin"

func NewRouter() *gin.Engine {
	r := gin.Default()

	r.SetTrustedProxies(nil)

	api := r.Group("/api")
	{
		api.GET("/health", Health)
	}

	return r
}
