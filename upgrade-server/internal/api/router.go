package api

import (
	"github.com/gin-gonic/gin"
)

// SetupRouter 设置路由
func SetupRouter(handler *Handler) *gin.Engine {
	router := gin.Default()

	// 健康检查
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy"})
	})

	api := router.Group("/api")
	{
		// 设备管理
		api.POST("/device/register", handler.RegisterDevice)
		api.POST("/heartbeat", handler.Heartbeat)
		api.GET("/device/:device_id", handler.GetDevice)
		api.GET("/devices", handler.ListDevices)

		// 版本管理
		api.GET("/version", handler.GetVersion)
		api.GET("/products", handler.GetProducts)

		// 产品管理（新增）
		api.POST("/products", handler.CreateProduct)
		api.GET("/products/all", handler.ListAllProducts)
		api.GET("/products/:product_id", handler.GetProduct)
		api.PUT("/products/:product_id", handler.UpdateProduct)
		api.DELETE("/products/:product_id", handler.DeleteProduct)
		
		// 产品版本管理（新增）
		api.POST("/products/:product_id/versions", handler.CreateProductVersion)
		api.GET("/products/:product_id/versions", handler.ListProductVersions)
		api.DELETE("/products/:product_id/versions/:version", handler.DeleteProductVersion)
		api.POST("/products/:product_id/upload", handler.UploadProductBinary)

		// 文件下载
		api.GET("/download/bin", handler.DownloadBin)
		api.GET("/download/db", handler.DownloadDb)
		api.GET("/download/config", handler.DownloadConfig)

		// 配置管理
		api.POST("/device/config", handler.UpdateDeviceConfig)
		api.POST("/device/config/request", handler.RequestDeviceConfig)
		api.POST("/device/config/upload", handler.UploadDeviceConfig)
		api.GET("/device/config/history", handler.ListConfigHistory)

		// 文件上传
		api.POST("/device/uploads/logs", handler.UploadLogs)
		api.POST("/device/uploads/db", handler.UploadDb)
		api.GET("/device/uploads", handler.ListUploads)
		api.GET("/device/uploads/:type/:filename", handler.DownloadUploadedFile)
		api.DELETE("/device/uploads/:type/:filename", handler.DeleteUploadedFile)
		api.POST("/device/logs/request", handler.RequestLogs)
		api.POST("/device/db/request", handler.RequestDb)

		// 命令管理
		api.POST("/command/ack", handler.AckCommand)
		api.GET("/device/commands", handler.ListCommands)
		api.DELETE("/command/:command_id", handler.CancelCommand)
		api.POST("/device/upgrade", handler.TriggerUpgrade)
	}

	return router
}
