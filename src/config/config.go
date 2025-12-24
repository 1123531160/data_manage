// config/config.go
package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config 应用配置结构体
type Config struct {
	Server struct {
		Port         string `yaml:"port"`
		ReadTimeout  int    `yaml:"read_timeout"`  // 秒
		WriteTimeout int    `yaml:"write_timeout"` // 秒
	} `yaml:"server"`
	Mongo struct {
		URI        string `yaml:"uri"`
		Database   string `yaml:"database"`
		Collection string `yaml:"collection"`
	} `yaml:"mongo"`
	Log struct {
		Level      string `yaml:"level"`       // debug, info, warn, error
		File       string `yaml:"file"`        // 日志文件路径，空则不写文件
		ConsoleOut bool   `yaml:"console_out"` // 是否输出到控制台
	} `yaml:"log"`
}

// defaultConfig 返回内置默认配置
func DefaultConfig() *Config {
	cfg := &Config{}
	cfg.Server.Port = "8080"
	cfg.Server.ReadTimeout = 10
	cfg.Server.WriteTimeout = 10

	cfg.Mongo.URI = "mongodb://localhost:27017"
	cfg.Mongo.Database = "testdb"
	cfg.Mongo.Collection = "testdata"

	cfg.Log.Level = "info"
	cfg.Log.File = "app.log"
	cfg.Log.ConsoleOut = true

	return cfg
}

// LoadConfig 加载配置
// - 如果 config.yaml 存在，解析它
// - 如果不存在，创建默认 config.yaml 并返回默认配置
func LoadConfig(filename string) (*Config, error) {
	// 检查文件是否存在
	if _, err := os.Stat(filename); os.IsNotExist(err) {
		// 文件不存在，生成默认配置文件
		fmt.Printf("配置文件 %s 不存在，正在创建默认配置...\n", filename)
		if err := os.WriteFile(filename, []byte(defaultConfigYAML()), 0644); err != nil {
			fmt.Printf("警告：无法创建默认配置文件 %s: %v\n", filename, err)
		}
		// 返回内置默认配置
		return DefaultConfig(), nil
	}

	// 文件存在，尝试读取并解析
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("解析 YAML 配置失败: %w", err)
	}

	return &cfg, nil
}
