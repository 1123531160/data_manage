// routes/routes.go
package routes

import (
	"dataManage/src/controllers"
	"dataManage/src/logger"
	"dataManage/src/middleware"

	"github.com/gin-gonic/gin"
)

// SetupRoutes 设置路由
func SetupRoutes(dataController *controllers.DataController, logger *logger.Logger) *gin.Engine {
	// 创建Gin引擎
	r := gin.Default()

	// 使用中间件
	r.Use(middleware.RequestIDMiddleware())
	r.Use(middleware.RecoveryWithLogger(logger))
	r.Use(middleware.LoggerToFile(logger))

	// API路由组
	api := r.Group("/api")
	{
		api.POST("/data", dataController.CreateData)
		api.GET("/data", dataController.GetData)
		api.PUT("/data", dataController.UpdateData)
		api.DELETE("/data", dataController.DeleteData)
	}

	// 健康检查路由
	r.GET("/health", dataController.HealthCheck)

	// 静态文件服务（可选）
	r.Static("/static", "./static")

	return r
}
