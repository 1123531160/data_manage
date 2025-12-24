// controllers/data_controller.go
package controllers

import (
	"context"
	"net/http"
	"time"

	"dataManage/src/database" // 替换为您的实际项目路径
	"dataManage/src/logger"   // 替换为您的实际项目路径
	"dataManage/src/model"    // 替换为您的实际项目路径

	"github.com/gin-gonic/gin"
)

// DataController 数据控制器
type DataController struct {
	service *database.MongoDBService
	logger  *logger.Logger
}

// NewDataController 创建数据控制器
func NewDataController(service *database.MongoDBService, logger *logger.Logger) *DataController {
	return &DataController{
		service: service,
		logger:  logger,
	}
}

// CreateData 创建数据
func (dc *DataController) CreateData(c *gin.Context) {
	var data model.DataModel
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, model.HTTPResponse{
			Success: false,
			Message: "无效的JSON数据: " + err.Error(),
		})
		dc.logger.Error("JSON解析失败: " + err.Error())
		return
	}

	// 验证数据
	if err := data.Validate(); err != nil {
		c.JSON(http.StatusBadRequest, model.HTTPResponse{
			Success: false,
			Message: err.Error(),
		})
		dc.logger.Warn("数据验证失败: " + err.Error())
		return
	}

	// 设置时间戳
	data.CreatedAt = time.Now()
	data.UpdatedAt = time.Now()
	result, err := dc.service.CreateData(&data)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.HTTPResponse{
			Success: false,
			Message: "数据存储失败",
		})
		dc.logger.Error("创建数据失败: " + err.Error())
		return
	}

	c.JSON(http.StatusOK, model.HTTPResponse{
		Success: true,
		Message: "数据创建成功",
		Data:    result,
	})
}

// GetData 获取数据
func (dc *DataController) GetData(c *gin.Context) {
	id := c.Query("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, model.HTTPResponse{
			Success: false,
			Message: "缺少ID参数",
		})
		return
	}

	result, err := dc.service.GetData(id)
	if err != nil {
		if err == model.ErrNotFound {
			c.JSON(http.StatusNotFound, model.HTTPResponse{
				Success: false,
				Message: "数据不存在",
			})
		} else {
			c.JSON(http.StatusInternalServerError, model.HTTPResponse{
				Success: false,
				Message: "查询数据失败",
			})
			dc.logger.Error("获取数据失败: " + err.Error())
		}
		return
	}

	c.JSON(http.StatusOK, model.HTTPResponse{
		Success: true,
		Message: "数据获取成功",
		Data:    result,
	})
}

// UpdateData 更新数据
func (dc *DataController) UpdateData(c *gin.Context) {
	var data model.DataModel
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, model.HTTPResponse{
			Success: false,
			Message: "无效的JSON数据: " + err.Error(),
		})
		dc.logger.Error("JSON解析失败: " + err.Error())
		return
	}

	if data.ID == "" {
		c.JSON(http.StatusBadRequest, model.HTTPResponse{
			Success: false,
			Message: "数据ID不能为空",
		})
		return
	}

	// 验证数据
	if err := data.Validate(); err != nil {
		c.JSON(http.StatusBadRequest, model.HTTPResponse{
			Success: false,
			Message: err.Error(),
		})
		dc.logger.Warn("数据验证失败: " + err.Error())
		return
	}

	// 设置更新时间戳
	data.UpdatedAt = time.Now()

	err := dc.service.UpdateData(&data)
	if err != nil {
		if err == model.ErrNotFound {
			c.JSON(http.StatusNotFound, model.HTTPResponse{
				Success: false,
				Message: "数据不存在",
			})
		} else {
			c.JSON(http.StatusInternalServerError, model.HTTPResponse{
				Success: false,
				Message: "数据更新失败",
			})
			dc.logger.Error("更新数据失败: " + err.Error())
		}
		return
	}

	c.JSON(http.StatusOK, model.HTTPResponse{
		Success: true,
		Message: "数据更新成功",
		Data:    data,
	})
}

// DeleteData 删除数据
func (dc *DataController) DeleteData(c *gin.Context) {
	id := c.Query("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, model.HTTPResponse{
			Success: false,
			Message: "缺少ID参数",
		})
		return
	}

	err := dc.service.DeleteData(id)
	if err != nil {
		if err == model.ErrNotFound {
			c.JSON(http.StatusNotFound, model.HTTPResponse{
				Success: false,
				Message: "数据不存在",
			})
		} else {
			c.JSON(http.StatusInternalServerError, model.HTTPResponse{
				Success: false,
				Message: "数据删除失败",
			})
			dc.logger.Error("删除数据失败: " + err.Error())
		}
		return
	}

	c.JSON(http.StatusOK, model.HTTPResponse{
		Success: true,
		Message: "数据删除成功",
	})
}

// HealthCheck 健康检查
func (dc *DataController) HealthCheck(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err := dc.service.GetClient().Ping(ctx, nil)
	if err != nil {
		c.JSON(http.StatusOK, model.HTTPResponse{
			Success: false,
			Message: "服务不健康 - MongoDB连接失败",
		})
		dc.logger.Error("健康检查失败 - MongoDB连接失败")
		return
	}

	c.JSON(http.StatusOK, model.HTTPResponse{
		Success: true,
		Message: "服务健康",
	})

	dc.logger.Info("健康检查通过")
}
