package router

import (
    "resume-parser-api/internal/controller"

    "github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
    r := gin.Default()

   api := r.Group("/api/v1")
{
    api.GET("/health", controller.HealthCheck)
    api.POST("/parse-resume", controller.UploadResume)
}

    return r
}