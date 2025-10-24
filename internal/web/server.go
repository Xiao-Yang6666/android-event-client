package web

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"android-event-client/configs"
	"android-event-client/internal/database"
	"android-event-client/internal/mqtt"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// Server Web服务器
type Server struct {
	config        *configs.Config
	mqttClient    *mqtt.Client
	db            *database.DB
	router        *gin.Engine
	httpServer    *http.Server
	wsHub         *WSHub
	configPath    string
}

// NewServer 创建新的Web服务器
func NewServer(config *configs.Config, mqttClient *mqtt.Client, db *database.DB, configPath string) *Server {
	// 设置Gin模式
	gin.SetMode(gin.ReleaseMode)

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(gin.Logger())

	// CORS配置
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// 创建WebSocket Hub
	wsHub := NewWSHub()

	server := &Server{
		config:     config,
		mqttClient: mqttClient,
		db:         db,
		router:     router,
		wsHub:      wsHub,
		configPath: configPath,
	}

	// 注册路由
	server.registerRoutes()

	return server
}

// registerRoutes 注册路由
func (s *Server) registerRoutes() {
	// 登录路由（不需要认证，需要在API组之前注册）
	s.router.POST("/api/login", s.handleLogin)

	// WebSocket路由（不需要认证中间件，因为WebSocket握手时难以传递token）
	ws := s.router.Group("/api/ws")
	s.registerWebSocketRoutes(ws)

	// API路由组
	api := s.router.Group("/api")

	// 认证中间件
	if s.config.Web.Auth.Enabled {
		api.Use(s.authMiddleware())
	}

	// 注册各个模块的路由
	s.registerConfigRoutes(api)
	s.registerLogRoutes(api)
	s.registerStatsRoutes(api)
	s.registerTestRoutes(api)
	s.registerSystemRoutes(api)

	// 静态文件服务（放在最后，使用NoRoute处理）
	s.setupStaticFiles()
}

// setupStaticFiles 设置静态文件服务
func (s *Server) setupStaticFiles() {
	// 使用NoRoute处理静态文件，避免与API路由冲突
	s.router.NoRoute(gin.WrapH(http.FileServer(http.Dir("./web/dist"))))
	log.Println("从文件系统加载前端文件: ./web/dist")
}

// Start 启动服务器
func (s *Server) Start() error {
	if !s.config.Web.Enabled {
		log.Println("Web服务器已禁用")
		return nil
	}

	// 启动WebSocket Hub
	go s.wsHub.Run()

	addr := fmt.Sprintf("%s:%d", s.config.Web.Host, s.config.Web.Port)
	s.httpServer = &http.Server{
		Addr:    addr,
		Handler: s.router,
	}

	log.Printf("Web服务器启动在 http://%s", addr)
	
	// 在goroutine中启动服务器
	go func() {
		if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Web服务器启动失败: %v", err)
		}
	}()

	return nil
}

// Stop 停止服务器
func (s *Server) Stop() error {
	if s.httpServer == nil {
		return nil
	}

	log.Println("正在停止Web服务器...")
	
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := s.httpServer.Shutdown(ctx); err != nil {
		return fmt.Errorf("关闭Web服务器失败: %v", err)
	}

	log.Println("Web服务器已停止")
	return nil
}

// BroadcastMessage 广播消息到WebSocket客户端
func (s *Server) BroadcastMessage(message interface{}) {
	s.wsHub.Broadcast(message)
}

