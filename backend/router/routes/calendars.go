package routes

import (
	"alexandrie/app"
	"alexandrie/controllers"
	"alexandrie/middlewares"
	"alexandrie/utils"

	"github.com/gin-gonic/gin"
)

func Calendars(app *app.App, router *gin.RouterGroup) {
	grp := router.Group("/calendars")
	ctrl := controllers.NewCalendarController(app)

	grp.POST("/fetch", middlewares.Auth(), utils.WP(ctrl.FetchCalendar))
}
