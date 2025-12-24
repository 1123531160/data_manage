// middleware/middleware.go
package middleware

import (
	"crypto/rand"
	"fmt"
	"time"

	"dataManage/src/logger"

	"github.com/gin-gonic/gin"
)

// LoggerToFile 日志中间件
func LoggerToFile(l *logger.Logger) gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		requestID, exists := param.Keys["requestID"]
		if !exists {
			requestID = "unknown"
		}
		l.Info("HTTP request",
			"request_id", requestID,
			"client_ip", param.ClientIP,
			"method", param.Method,
			"path", param.Path,
			"status", param.StatusCode,
			"latency_ms", param.Latency.Milliseconds(),
			"error", param.ErrorMessage,
		)
		return ""
	})
}

// RecoveryWithLogger 恢复中间件
func RecoveryWithLogger(l *logger.Logger) gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		if recovered != nil {
			errMsg := fmt.Sprintf("%v", recovered)
			requestID, _ := c.Get("requestID")
			l.Error("Panic recovered",
				"request_id", requestID,
				"error", errMsg,
			)
			c.JSON(500, gin.H{
				"success":    false,
				"message":    "Internal Server Error",
				"request_id": requestID,
			})
		}
	})
}

// RequestIDMiddleware 请求ID中间件
func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = generateRequestID()
		}
		c.Set("requestID", requestID)
		c.Header("X-Request-ID", requestID)
		c.Next()
	}
}

// generateRequestID 生成请求ID
func generateRequestID() string {
	// 时间戳（毫秒）
	ts := time.Now().UnixMilli()

	// 8 字节随机数（16 进制 = 16 字符）
	b := make([]byte, 8)
	rand.Read(b)
	randomPart := fmt.Sprintf("%x", b)

	return fmt.Sprintf("%013d-%s", ts, randomPart)
}
