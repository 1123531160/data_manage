package config

// defaultConfigYAML 返回带注释的默认 YAML 内容（用于生成文件）
func defaultConfigYAML() string {
	return `# 应用服务器配置
server:
  port: "8080"            # 监听端口
  read_timeout: 10        # 读超时（秒）
  write_timeout: 10       # 写超时（秒）

# MongoDB 连接配置
mongo:
  uri: "mongodb://localhost:27017"
  database: "testdb"
  collection: "testdata"

# 日志配置
log:
  level: "info"           # 日志级别: debug, info, warn, error
  file: "app.log"         # 日志文件路径（留空则不写入文件）
  console_out: true       # 是否同时输出到控制台
`
}
