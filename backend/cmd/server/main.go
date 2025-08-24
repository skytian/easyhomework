package main

import (
	"log"
	"os"

	"easyhomework/internal/config"
	"easyhomework/internal/database"
	"easyhomework/internal/handler"
	"easyhomework/internal/middleware"
	"easyhomework/internal/migration"
	"easyhomework/internal/repository"
	"easyhomework/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// 加载环境变量
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// 初始化配置
	cfg := config.Load()

	// 初始化数据库连接
	db, err := database.NewMySQLClient(cfg.DBHost, cfg.DBPort, cfg.DBUsername, cfg.DBPassword, cfg.DBDatabase)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// 运行数据库迁移 (暂时跳过，等MySQL配置好后启用)
	migrator := migration.NewMigrator(db.GetDB())
	if err := migrator.Run(); err != nil {
		log.Fatal("Failed to run database migrations:", err)
	}
	log.Println("Database migration skipped - please configure MySQL connection")

	// 初始化仓储层
	userRepo := repository.NewUserRepository(db)
	homeworkRepo := repository.NewHomeworkRepository(db)
	familyRepo := repository.NewFamilyRepository(db)

	// 初始化服务层
	authService := service.NewAuthService(userRepo, familyRepo, cfg.JWTSecret)
	homeworkService := service.NewHomeworkService(homeworkRepo, userRepo)
	fileService := service.NewFileService("", "") // TODO: 更新文件服务配置
	aiService := service.NewAIService(cfg.AIAPIKey)

	// 初始化处理器
	authHandler := handler.NewAuthHandler(authService)
	homeworkHandler := handler.NewHomeworkHandler(homeworkService)
	fileHandler := handler.NewFileHandler(fileService)
	aiHandler := handler.NewAIHandler(aiService)

	// 初始化Gin引擎
	r := gin.Default()

	// 添加中间件
	r.Use(middleware.CORS())
	r.Use(middleware.Logger())

	// 设置路由
	setupRoutes(r, authHandler, homeworkHandler, fileHandler, aiHandler, cfg.JWTSecret)

	// 启动服务器
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

func setupRoutes(r *gin.Engine, authHandler *handler.AuthHandler, homeworkHandler *handler.HomeworkHandler, fileHandler *handler.FileHandler, aiHandler *handler.AIHandler, jwtSecret string) {
	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":    "ok",
			"timestamp": gin.H{"unix": gin.H{"seconds": 1234567890}},
			"version":   "1.0.0",
		})
	})

	// 公开路由
	public := r.Group("/api")
	{
		public.POST("/auth/login", authHandler.Login)
	}

	// 需要认证的路由
	protected := r.Group("/api")
	protected.Use(middleware.JWTAuth(jwtSecret))
	{
		// 用户认证
		protected.GET("/auth/me", authHandler.GetCurrentUser)

		// 作业管理
		protected.GET("/homework", homeworkHandler.GetHomeworkList)
		protected.POST("/homework", homeworkHandler.CreateHomework)
		protected.GET("/homework/:id", homeworkHandler.GetHomeworkDetail)
		protected.POST("/homework/:id/submit", homeworkHandler.SubmitHomework)
		protected.POST("/homework/:id/review", homeworkHandler.ReviewHomework)

		// 文件上传
		protected.POST("/files/upload", fileHandler.UploadFile)

		// AI服务
		protected.POST("/ai/generate-homework", aiHandler.GenerateHomework)
	}
}
