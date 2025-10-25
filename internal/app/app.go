package app

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"android-event-client/configs"
	"android-event-client/internal/database"
	"android-event-client/internal/mqtt"
	"android-event-client/internal/web"
)

// App 应用程序类
type App struct {
	config         *configs.Config
	client         *mqtt.Client
	handlerManager *HandlerManager
	webServer      *web.Server
	database       *database.DB
	configPath     string
}

// NewApp 创建新的应用程序实例
func NewApp(configPath string) (*App, error) {
	// 加载配置
	config, err := configs.LoadConfig(configPath)
	if err != nil {
		return nil, err
	}

	// 获取当前工作目录
	workDir, err := os.Getwd()
	if err != nil {
		workDir = "."
	}

	// 解析相对路径为基于当前工作目录的绝对路径
	config.ResolveRelativePaths(workDir)

	log.Printf("已加载配置，MQTT服务器: %s:%d", config.MQTT.Broker, config.MQTT.Port)
	log.Printf("工作目录: %s", workDir)
	log.Printf("数据库目录: %s", config.Database.Directory)

	// 初始化数据库
	var db *database.DB
	if config.Database.Enabled {
		var err error
		db, err = database.NewDB(config.Database.Directory)
		if err != nil {
			return nil, fmt.Errorf("初始化数据库失败: %v", err)
		}
		log.Println("数据库已启用")
	}

	// 创建MQTT客户端
	client := mqtt.NewClient(config)

	// 创建处理器管理器
	handlerManager := NewHandlerManager(config, client, db)

	// 创建Web服务器
	webServer := web.NewServer(config, client, db, configPath)

	return &App{
		config:         config,
		client:         client,
		handlerManager: handlerManager,
		webServer:      webServer,
		database:       db,
		configPath:     configPath,
	}, nil
}

// Run 运行应用程序
func (a *App) Run() error {
	// 确保目录存在
	a.ensureDirectories()

	// 注册处理器
	a.handlerManager.RegisterAllHandlers()

	// 启动Web服务器
	if err := a.webServer.Start(); err != nil {
		log.Printf("警告: Web服务器启动失败: %v", err)
	}

	// 连接MQTT服务器
	if err := a.client.Connect(); err != nil {
		return err
	}

	log.Printf("Android SMS Client 已启动，正在监听主题: %s", a.config.MQTT.Topic)

	// 在Windows和Linux上自动打开浏览器
	if a.config.Web.Enabled && (runtime.GOOS == "windows" || runtime.GOOS == "linux") {
		webURL := fmt.Sprintf("http://localhost:%d", a.config.Web.Port)
		log.Printf("Web管理界面: %s", webURL)
		log.Printf("默认账号: admin / admin123")

		// 延迟2秒后打开浏览器，给Web服务器启动时间
		go func() {
			time.Sleep(2 * time.Second)
			var cmd *exec.Cmd
			switch runtime.GOOS {
			case "windows":
				cmd = exec.Command("cmd", "/c", "start", webURL)
			case "linux":
				cmd = exec.Command("xdg-open", webURL)
			}
			if cmd != nil {
				if err := cmd.Start(); err != nil {
					log.Printf("无法打开浏览器: %v", err)
				}
			}
		}()
	}

	// 等待中断信号
	a.waitForInterrupt()

	return nil
}

// ensureDirectories 确保所有必要的目录存在
func (a *App) ensureDirectories() {
	// 所有数据现在都通过数据库存储
}

// waitForInterrupt 等待中断信号
func (a *App) waitForInterrupt() {
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig

	// 断开连接
	a.Shutdown()
}

// Shutdown 关闭应用程序
func (a *App) Shutdown() {
	log.Println("正在关闭应用程序...")

	// 停止Web服务器
	if a.webServer != nil {
		if err := a.webServer.Stop(); err != nil {
			log.Printf("停止Web服务器时出错: %v", err)
		}
	}

	// 断开MQTT连接
	if a.client != nil {
		a.client.Disconnect()
	}

	// 关闭数据库连接
	if a.database != nil {
		if err := a.database.Close(); err != nil {
			log.Printf("关闭数据库时出错: %v", err)
		}
	}

	log.Println("Android SMS Client 已停止")
}

// GetWebServer 获取Web服务器实例
func (a *App) GetWebServer() *web.Server {
	return a.webServer
}

// GetConfig 获取配置
func (a *App) GetConfig() *configs.Config {
	return a.config
}
