package controller

import (
	"net/http"
	model "resume-parser-api/internal/models"
	"resume-parser-api/internal/service"

	"github.com/gin-gonic/gin"
)

func HealthCheck(c *gin.Context) {
    data := service.GetHealthMessage()

    response := model.APIResponse{
        Status:  "success",
        Message: "API is working",
        Data:    data,
    }

    c.JSON(http.StatusOK, response)
}