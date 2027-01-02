package controllers

import (
	"alexandrie/app"
	"alexandrie/services"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

type CalendarController interface {
	FetchCalendar(c *gin.Context) (int, any)
}

func NewCalendarController(app *app.App) CalendarController {
	return &Controller{app: app}
}

func (ctr *Controller) FetchCalendar(c *gin.Context) (int, any) {
	if _, err := actorFromRequest(c); err != nil {
		return statusFromAccessError(err), err
	}

	var body struct {
		URL string `json:"url" binding:"required,max=2048"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		return http.StatusBadRequest, err
	}

	content, err := ctr.app.Services.Calendar.Fetch(c.Request.Context(), body.URL)
	if err != nil {
		return statusFromCalendarError(err), err
	}
	return http.StatusOK, content
}

func statusFromCalendarError(err error) int {
	switch {
	case errors.Is(err, services.ErrCalendarInvalidURL):
		return http.StatusBadRequest
	case errors.Is(err, services.ErrCalendarExpired):
		return http.StatusGone
	case errors.Is(err, services.ErrCalendarTooLarge):
		return http.StatusRequestEntityTooLarge
	case errors.Is(err, services.ErrCalendarInvalid):
		return http.StatusUnprocessableEntity
	default:
		return http.StatusFailedDependency
	}
}
