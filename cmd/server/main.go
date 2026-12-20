package main

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/coding-shenanigans/alchemist-service/internal/config"
	"github.com/coding-shenanigans/alchemist-service/internal/constant"
	"github.com/coding-shenanigans/alchemist-service/internal/handler"
	"github.com/coding-shenanigans/alchemist-service/internal/middleware"
)

func main() {
	config.Load()

	router := gin.Default()
	router.Use(cors.New(config.GetCorsConfig()))

	// Sets a memory limit when parsing multipart forms.
	// This does not limit the request size. It just writes excess data to disk
	// instead of memory.
	router.MaxMultipartMemory = constant.MaxImageSizeBuffered

	publicRouterGroup := router.Group("/")
	protectedRouterGroup := router.Group("/", middleware.RequiredAuthMiddleware())
	hybridRouterGroup := router.Group("/", middleware.OptionalAuthMiddleware())

	handler.RegisterEndpoints(
		publicRouterGroup,
		protectedRouterGroup,
		hybridRouterGroup,
	)

	router.Run(":" + config.Port)
}
