// logger/logger.go
package logger

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// LogEntry 结构化日志条目
type LogEntry struct {
	Timestamp time.Time              `json:"timestamp"`
	Level     string                 `json:"level"`
	Message   string                 `json:"message"`
	Fields    map[string]interface{} `json:"fields,omitempty"`
}

// Logger 自定义结构化日志记录器
type Logger struct {
	level      string
	file       string
	consoleOut bool
}

// NewLogger 创建新的日志记录器
func NewLogger(level, file string, consoleOut bool) *Logger {
	return &Logger{
		level:      level,
		file:       file,
		consoleOut: consoleOut,
	}
}

// buildLogEntry 构建日志条目
func (l *Logger) buildLogEntry(level, message string, keysAndValues ...interface{}) (*LogEntry, error) {
	fields := make(map[string]interface{})

	// 解析 key-value 对
	if len(keysAndValues)%2 != 0 {
		return nil, fmt.Errorf("odd number of key-value pairs")
	}

	for i := 0; i < len(keysAndValues); i += 2 {
		key, ok := keysAndValues[i].(string)
		if !ok {
			return nil, fmt.Errorf("key at index %d is not a string", i)
		}
		value := keysAndValues[i+1]
		fields[key] = value
	}

	entry := &LogEntry{
		Timestamp: time.Now(),
		Level:     level,
		Message:   message,
		Fields:    fields,
	}

	return entry, nil
}

// logOutput 实际输出日志
func (l *Logger) logOutput(entry *LogEntry) {
	logData, err := json.Marshal(entry)
	if err != nil {
		// 如果 JSON 序列化失败，回退到简单格式
		fmt.Fprintf(os.Stderr, "Failed to marshal log entry: %v\n", err)
		return
	}

	logStr := string(logData)

	// 输出到控制台
	if l.consoleOut {
		fmt.Println(logStr)
	}

	// 输出到文件
	if l.file != "" {
		f, err := os.OpenFile(l.file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err == nil {
			defer f.Close()
			f.WriteString(logStr + "\n")
		}
	}
}

// Info 记录信息日志（支持结构化字段）
func (l *Logger) Info(message string, keysAndValues ...interface{}) {
	if !l.shouldLog("info") {
		return
	}
	entry, err := l.buildLogEntry("info", message, keysAndValues...)
	if err != nil {
		l.logError(err)
		return
	}
	l.logOutput(entry)
}

// Error 记录错误日志
func (l *Logger) Error(message string, keysAndValues ...interface{}) {
	if !l.shouldLog("error") {
		return
	}
	entry, err := l.buildLogEntry("error", message, keysAndValues...)
	if err != nil {
		l.logError(err)
		return
	}
	l.logOutput(entry)
}

// Warn 记录警告日志
func (l *Logger) Warn(message string, keysAndValues ...interface{}) {
	if !l.shouldLog("warn") {
		return
	}
	entry, err := l.buildLogEntry("warn", message, keysAndValues...)
	if err != nil {
		l.logError(err)
		return
	}
	l.logOutput(entry)
}

// Debug 记录调试日志
func (l *Logger) Debug(message string, keysAndValues ...interface{}) {
	if !l.shouldLog("debug") {
		return
	}
	entry, err := l.buildLogEntry("debug", message, keysAndValues...)
	if err != nil {
		l.logError(err)
		return
	}
	l.logOutput(entry)
}

// shouldLog 判断是否应该记录该级别的日志
func (l *Logger) shouldLog(level string) bool {
	levelPriority := map[string]int{
		"debug": 0,
		"info":  1,
		"warn":  2,
		"error": 3,
	}

	currentPriority, ok := levelPriority[l.level]
	if !ok {
		currentPriority = 1 // 默认 info
	}

	msgPriority, ok := levelPriority[level]
	if !ok {
		return false
	}

	return msgPriority >= currentPriority
}

// logError 记录内部错误
func (l *Logger) logError(err error) {
	msg := fmt.Sprintf("Logger internal error: %v", err)
	if l.consoleOut {
		fmt.Fprintf(os.Stderr, "%s\n", msg)
	}
	if l.file != "" {
		f, err := os.OpenFile(l.file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err == nil {
			defer f.Close()
			f.WriteString(msg + "\n")
		}
	}
}
