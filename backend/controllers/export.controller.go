package controllers

import (
	"alexandrie/app"
	"alexandrie/types"
	"alexandrie/utils"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ExportController interface {
	CreateExport(c *gin.Context) (int, any)
	GetExportStatus(c *gin.Context) (int, any)
	CancelExport(c *gin.Context) (int, any)
}

func NewExportController(app *app.App) ExportController {
	return &Controller{
		app: app,
	}
}

// CreateExport starts an asynchronous export job
// @Method POST
// @Description Export the user's documents as Markdown files in a folder tree (zip). Returns a job ID for tracking progress.
// @Router /export [post]
func (ctr *Controller) CreateExport(c *gin.Context) (int, any) {
	userId, err := utils.GetUserIdCtx(c)
	if err != nil {
		return http.StatusBadRequest, err
	}

	var options types.ExportOptions
	if err := c.ShouldBindJSON(&options); err != nil {
		return http.StatusBadRequest, errors.New("invalid export options")
	}
	if options.Format == "" {
		options.Format = types.ExportFormatMarkdown
	}
	if !options.Format.IsValid() {
		return http.StatusBadRequest, errors.New("unsupported export format")
	}

	jobId, err := ctr.app.Services.Export.CreateExportAsync(userId, options, ctr.app.MinioClient, ctr.app.SignerClient)
	if err != nil {
		return http.StatusInternalServerError, err
	}

	return http.StatusAccepted, gin.H{"job_id": jobId}
}

// GetExportStatus returns the current status of an export job
// @Method GET
// @Description Get the status of an ongoing or completed export job.
// @Router /export/:jobId [get]
func (ctr *Controller) GetExportStatus(c *gin.Context) (int, any) {
	userId, err := utils.GetUserIdCtx(c)
	if err != nil {
		return http.StatusBadRequest, err
	}

	jobId := c.Param("jobId")
	if jobId == "" {
		return http.StatusBadRequest, errors.New("job ID is required")
	}

	job, err := ctr.app.Services.Export.GetExportStatus(userId, jobId)
	if err != nil {
		return http.StatusNotFound, err
	}

	return http.StatusOK, job
}

// CancelExport cancels an ongoing export job
// @Method DELETE
// @Description Cancel an ongoing export job.
// @Router /export/:jobId [delete]
func (ctr *Controller) CancelExport(c *gin.Context) (int, any) {
	userId, err := utils.GetUserIdCtx(c)
	if err != nil {
		return http.StatusBadRequest, err
	}

	jobId := c.Param("jobId")
	if jobId == "" {
		return http.StatusBadRequest, errors.New("job ID is required")
	}

	if err := ctr.app.Services.Export.CancelExport(userId, jobId); err != nil {
		return http.StatusBadRequest, err
	}

	return http.StatusOK, gin.H{"message": "Export job cancelled successfully"}
}
