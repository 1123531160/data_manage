// model/model.go
package model

import (
	"time"
)

// HTTPResponse 通用HTTP响应结构
type HTTPResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// DataModel 数据模型
type DataModel struct {
	ID        string      `json:"id,omitempty" bson:"_id,omitempty"`
	Name      string      `json:"name"`
	Value     interface{} `json:"value"`
	CreatedAt time.Time   `json:"created_at"`
	UpdatedAt time.Time   `json:"updated_at"`
}

// Validate 验证数据模型
func (dm *DataModel) Validate() error {
	if dm.Name == "" {
		return ErrNameRequired
	}
	return nil
}

// 自定义错误
var (
	ErrNameRequired = &DataError{"name字段不能为空"}
	ErrNotFound     = &DataError{"数据不存在"}
	ErrInvalidData  = &DataError{"无效的数据"}
)

// DataError 数据错误类型
type DataError struct {
	Message string
}

func (e *DataError) Error() string {
	return e.Message
}
