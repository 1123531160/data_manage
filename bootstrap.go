package main

import (
	"context"
	"dataManage/src/config"
	"dataManage/src/controllers"
	"dataManage/src/database"
	"dataManage/src/logger"
	"dataManage/src/routes"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

func initConfig() *config.Config {
	cfg, err := config.LoadConfig("./deploy/config.yaml")
	if err != nil {
		log.Printf("配置文件加载失败: %v, 使用默认配置", err)
		cfg = config.DefaultConfig()
	}
	return cfg
}

func initLogger(cfg *config.Config) *logger.Logger {
	l := logger.NewLogger(cfg.Log.Level, cfg.Log.File, cfg.Log.ConsoleOut)
	l.Info("配置初始化完成")
	return l
}

func initDatabase(cfg *config.Config, l *logger.Logger) *database.MongoDBService {
	service, err := database.NewMongoDBService(
		cfg.Mongo.URI,
		cfg.Mongo.Database,
		cfg.Mongo.Collection,
		l,
	)
	if err != nil {
		l.Error("MongoDB初始化失败: " + err.Error())
		os.Exit(1)
	}
	l.Info("MongoDB 连接成功")
	return service
}

func setupRouter(cfg *config.Config, service *database.MongoDBService, l *logger.Logger) *gin.Engine {
	dataController := controllers.NewDataController(service, l)
	return routes.SetupRoutes(dataController, l)
}

func createHTTPServer(cfg *config.Config, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      handler,
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.WriteTimeout) * time.Second,
	}
}

func startServer(server *http.Server, l *logger.Logger, port string) {
	go func() {
		l.Info("服务器启动在端口 " + port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			l.Error("服务器启动失败: " + err.Error())
		}
	}()
}

func waitForShutdown(server *http.Server, l *logger.Logger) {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	l.Info("接收到退出信号，开始关闭服务器...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		l.Error("服务器关闭失败: " + err.Error())
	}

	l.Info("服务器已关闭")
}
