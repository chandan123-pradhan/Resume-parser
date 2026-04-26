package controller

import (
	"net/http"
	model "resume-parser-api/internal/models"
	"resume-parser-api/internal/service"

	"github.com/gin-gonic/gin"
)

func UploadResume(c *gin.Context) {
    file, err := c.FormFile("resume")
    if err != nil {
        c.JSON(http.StatusBadRequest, model.APIResponse{
            Status:  "error",
            Message: "Resume file is required",
        })
        return
    }

    result, err := service.HandleResumeUpload(file)
    if err != nil {
        c.JSON(http.StatusInternalServerError, model.APIResponse{
            Status:  "error",
            Message: err.Error(),
        })
        return
    }

    c.JSON(http.StatusOK, model.APIResponse{
        Status:  "success",
        Message: "Resume uploaded successfully",
        Data:    result,
    })
}