package main

import (
	"context"
	"errors"
	"course-system/config"
	"course-system/router"
	"course-system/utils"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

func main() {
	// 1. 加载配置文件
	cfg, err := config.Load("./config.yaml")
	if err != nil {
		slog.Error("加载配置文件失败", "err", err)
		os.Exit(1)
	}
	slog.Info("配置加载成功", "port", cfg.Server.Port)

	// 2. 连接数据库：只打慢查询和错误日志，不开全量 SQL 日志
	db, err := gorm.Open(mysql.Open(cfg.DB.DSN()), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{
			SingularTable: true,
		},
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		slog.Error("MySQL数据库连接失败", "err", err)
		os.Exit(1)
	}
	slog.Info("MySQL数据库连接成功", "Host", cfg.DB.Host, "dbname", cfg.DB.DBName)

	// 连接池：上限防打爆，MaxLifetime 防止 MySQL 长连接被服务端掐掉
	sqlDB, err := db.DB()
	if err != nil {
		slog.Error("获取底层连接失败", "err", err)
		os.Exit(1)
	}
	sqlDB.SetMaxOpenConns(20)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(time.Hour)

	// 3. 连接 Redis
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		slog.Error("Redis连接失败", "err", err)
		os.Exit(1)
	}
	slog.Info("Redis连接成功", "Host", cfg.Redis.Addr)

	// 4. 组装依赖：main 只造基础设施，各业务模块在 router 包里自己组装
	jwtManager := utils.NewJWTManager(cfg.JWT.Secret, cfg.JWT.Exp)

	// 5. 路由注册在 router 包，新增模块时 main 不用动
	r := gin.New()
	router.Setup(r, router.Deps{
		DB:    db,
		Redis: rdb,
		JWT:   jwtManager,
	})

	// 6. 启动 HTTP 服务器：带超时，Ctrl+C 优雅关停
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go func() {
		slog.Info("启动 HTTP 服务器", "Port", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("HTTP 服务器启动失败", "err", err)
			stop()
		}
	}()

	<-ctx.Done()
	slog.Info("收到退出信号，等待在途请求处理完...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("服务器关闭超时，剩余请求被中断", "err", err)
	}
	slog.Info("HTTP 服务器已退出")
}
