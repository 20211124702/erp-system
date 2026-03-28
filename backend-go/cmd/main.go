package main

import (
	"erp-backend/internal/handler"
	"erp-backend/internal/middleware"
	"erp-backend/internal/model"
	"erp-backend/internal/repository"
	"erp-backend/internal/service"
	"erp-backend/pkg/config"
	"erp-backend/pkg/logger"
	"erp-backend/pkg/redis"
	"fmt"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// 初始化配置
	config.Init()

	// 初始化日志
	logger.Init()

	// 数据库连接配置
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=%s",
		config.GetString("database.host"),
		config.GetString("database.user"),
		config.GetString("database.password"),
		config.GetString("database.dbname"),
		config.GetString("database.port"),
		config.GetString("database.sslmode"),
		config.GetString("database.timezone"),
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		logger.Fatal("Failed to connect database: " + err.Error())
	}

	// 自动迁移表结构
	db.AutoMigrate(
		&model.User{},
		&model.Department{},
		&model.Role{},
		&model.Menu{},
	)

	// 初始化Redis（可选）
	redis.Init()

	// 创建Gin实例
	r := gin.Default()

	// 注册中间件
	r.Use(middleware.Cors())
	r.Use(middleware.Logger())
	r.Use(middleware.Recovery())

	// 初始化依赖
	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService)

	// 注册路由
	api := r.Group("/api/v1")
	{
		// 公开路由
		public := api.Group("/public")
		{
			public.POST("/register", userHandler.Register)
			public.POST("/login", userHandler.Login)
		}

		// 需要认证的路由
		authorized := api.Group("/")
		authorized.Use(middleware.JWTAuth())
		{
			// 用户管理
			user := authorized.Group("/users")
			{
				user.GET("/me", userHandler.GetUserInfo)
				user.GET("", userHandler.GetUserList)
				user.PUT("/:id", userHandler.UpdateUser)
				user.DELETE("/:id", userHandler.DeleteUser)
			}
		}
	}

	// 启动服务
	port := config.GetString("server.port")
	if port == "" {
		port = "8080"
	}
	logger.Info("Server starting on port " + port)
	logger.Info("API Documentation: http://localhost:" + port + "/api/v1")
	if err := r.Run(":" + port); err != nil {
		logger.Fatal("Failed to start server: " + err.Error())
	}
}
