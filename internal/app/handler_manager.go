package app

import (
	"log"
	"runtime"

	"android-event-client/configs"
	"android-event-client/internal/database"
	"android-event-client/internal/handlers"
	"android-event-client/internal/mqtt"
	"android-event-client/pkg/utils"
)

// HandlerManager 处理器管理器
type HandlerManager struct {
	config *configs.Config
	client *mqtt.Client
	db     *database.DB
}

// NewHandlerManager 创建处理器管理器
func NewHandlerManager(config *configs.Config, client *mqtt.Client, db *database.DB) *HandlerManager {
	return &HandlerManager{
		config: config,
		client: client,
		db:     db,
	}
}

// RegisterAllHandlers 注册所有处理器
func (m *HandlerManager) RegisterAllHandlers() {
	// 注册数据库处理器（最高优先级）
	m.registerDatabaseHandler()

	// 注册验证码处理器
	m.registerVerificationCodeHandlers()

	// 注册钉钉处理器
	m.registerDingTalkHandler()

	// 注册通知处理器
	m.registerNotificationHandler()
}

// registerDatabaseHandler 注册数据库处理器
func (m *HandlerManager) registerDatabaseHandler() {
	if m.config.Database.Enabled && m.db != nil {
		dbHandler, err := handlers.NewDatabaseHandler(m.db)
		if err != nil {
			log.Fatalf("创建数据库处理器失败: %v", err)
		}

		if err := m.client.AddHandler(dbHandler); err != nil {
			log.Fatalf("注册数据库处理器失败: %v", err)
		}

		log.Println("已启用数据库存储")
	}
}

// registerVerificationCodeHandlers 注册验证码相关处理器
func (m *HandlerManager) registerVerificationCodeHandlers() {
	// 剪贴板处理器
	if m.config.Handlers.VerificationCode.Enabled && m.config.Handlers.VerificationCode.Clipboard {
		clipboardHandler := handlers.NewClipboardHandler(true)
		if err := m.client.AddHandler(clipboardHandler); err != nil {
			log.Fatalf("注册剪贴板处理器失败: %v", err)
		}

		// 检查剪贴板支持
		clipboardUtil := utils.NewClipboardUtil()
		if clipboardUtil.IsSupported() {
			log.Println("已启用验证码自动复制到剪贴板功能")
		} else {
			log.Printf("当前系统 (%s) 不支持自动复制到剪贴板功能", runtime.GOOS)
		}
	}
}

// registerDingTalkHandler 注册钉钉处理器
func (m *HandlerManager) registerDingTalkHandler() {
	if m.config.DingTalk.Enabled {
		dingTalkHandler := handlers.NewDingTalkHandler(&m.config.DingTalk)
		if err := m.client.AddHandler(dingTalkHandler); err != nil {
			log.Fatalf("注册钉钉处理器失败: %v", err)
		}

		log.Println("已启用钉钉推送功能")
		if len(m.config.DingTalk.AccessToken) > 10 {
			log.Printf("钉钉AccessToken: %s...", m.config.DingTalk.AccessToken[:10])
		}
	}
}

// registerNotificationHandler 注册通知处理器
func (m *HandlerManager) registerNotificationHandler() {
	if m.config.Handlers.Notification.Enabled {
		notificationHandler := handlers.NewNotificationHandler(
			&m.config.Handlers.Notification,
			&m.config.DingTalk,
		)

		if err := m.client.AddHandler(notificationHandler); err != nil {
			log.Fatalf("注册通知处理器失败: %v", err)
		}

		// 根据操作系统输出不同的日志信息
		if runtime.GOOS == "windows" {
			if m.config.Handlers.Notification.ShowInWindows {
				log.Println("已启用Windows系统通知功能")
			}
		} else {
			if m.config.Handlers.Notification.UseDingTalkInLinux && m.config.DingTalk.Enabled {
				log.Println("已启用Linux环境下的钉钉通知功能")
			}
		}
	}
}
