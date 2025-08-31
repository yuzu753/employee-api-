package web

import (
	"github.com/gin-gonic/gin"
	"employee_api/src/interface/web/controller"
	"employee_api/src/interface/web/middleware"
)

func NewRouter(
	mLog middleware.LoggingMiddleware,
	mMask middleware.MaskingMiddleware,
	ec *controller.EmployeeController,
	hc *controller.HealthController,
) *gin.Engine {
	r := gin.New()
	r.Use(gin.HandlerFunc(mLog), gin.Recovery(), gin.HandlerFunc(mMask))

	v1 := r.Group("/api/v1")
	{
		v1.GET("/health", hc.Ping)

		v1.POST("/employees", ec.Create)
		v1.GET("/employees", ec.Search)
		v1.GET("/employees/:id", ec.Get)
		v1.PUT("/employees/:id", ec.Update)
		v1.DELETE("/employees/:id", ec.Delete)
	}
	return r
}