package routs

import (
	"bookmyshow/controllers"

	"github.com/gin-gonic/gin"
)

func Authrouts(r *gin.Engine) {
	r.POST("/sigup", controllers.Sigup)
	r.POST("/login", controllers.Login)
	r.POST("/adminsigup", controllers.AdminSigup)
	r.POST("/adminlogin", controllers.AdminLogin)
}
