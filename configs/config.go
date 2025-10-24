package configs

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config 应用程序配置结构
type Config struct {
	MQTT     MQTTConfig     `yaml:"mqtt" json:"mqtt"`
	Handlers HandlersConfig `yaml:"handlers" json:"handlers"`
	DingTalk DingTalkConfig `yaml:"dingtalk" json:"dingtalk"`
	Web      WebConfig      `yaml:"web" json:"web"`
	Database DatabaseConfig `yaml:"database" json:"database"`
}

// MQTTConfig MQTT配置
type MQTTConfig struct {
	Broker     string `yaml:"broker" json:"broker"`
	Port       int    `yaml:"port" json:"port"`
	ClientID   string `yaml:"client_id" json:"client_id"`
	Username   string `yaml:"username" json:"username"`
	Password   string `yaml:"password" json:"password"`
	Topic      string `yaml:"topic" json:"topic"`
	QoS        int    `yaml:"qos" json:"qos"`
	UseTLS     bool   `yaml:"use_tls" json:"use_tls"`         // 是否使用TLS
	SkipVerify bool   `yaml:"skip_verify" json:"skip_verify"` // 是否跳过服务器证书验证
}

// DingTalkConfig 钉钉机器人配置
type DingTalkConfig struct {
	Enabled    bool     `yaml:"enabled" json:"enabled"`           // 是否启用钉钉推送
	AccessToken string  `yaml:"access_token" json:"access_token"` // 钉钉机器人访问令牌
	Secret     string   `yaml:"secret" json:"secret"`             // 钉钉机器人加签密钥
	AtMobiles  []string `yaml:"at_mobiles" json:"at_mobiles"`     // 需要@的手机号列表
	IsAtAll    bool     `yaml:"is_at_all" json:"is_at_all"`       // 是否@所有人
}

// WebConfig Web服务器配置
type WebConfig struct {
	Enabled bool       `yaml:"enabled" json:"enabled"` // 是否启用Web服务
	Port    int        `yaml:"port" json:"port"`       // 端口号
	Host    string     `yaml:"host" json:"host"`       // 监听地址
	Auth    AuthConfig `yaml:"auth" json:"auth"`       // 认证配置
}

// AuthConfig 认证配置
type AuthConfig struct {
	Enabled  bool   `yaml:"enabled" json:"enabled"`   // 是否启用认证
	Username string `yaml:"username" json:"username"` // 用户名
	Password string `yaml:"password" json:"password"` // 密码
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Enabled   bool   `yaml:"enabled" json:"enabled"`     // 是否启用数据库
	Directory string `yaml:"directory" json:"directory"` // 数据库文件目录
}

// HandlersConfig 处理器配置
type HandlersConfig struct {
	VerificationCode VerificationCodeConfig `yaml:"verification_code" json:"verification_code"`
	Logger           LoggerConfig           `yaml:"logger" json:"logger"`
	Statistics       StatisticsConfig       `yaml:"statistics" json:"statistics"`
	Notification     NotificationConfig     `yaml:"notification" json:"notification"`
}

// VerificationCodeConfig 验证码处理器配置
type VerificationCodeConfig struct {
	Enabled     bool   `yaml:"enabled" json:"enabled"`
	Clipboard   bool   `yaml:"clipboard" json:"clipboard"`
}

// LoggerConfig 日志处理器配置
type LoggerConfig struct {
	Enabled    bool   `yaml:"enabled" json:"enabled"`
	Directory  string `yaml:"directory" json:"directory"`
	JSONFormat bool   `yaml:"json_format" json:"json_format"`
}

// StatisticsConfig 统计处理器配置
type StatisticsConfig struct {
	Enabled      bool   `yaml:"enabled" json:"enabled"`
	Directory    string `yaml:"directory" json:"directory"`
	SaveInterval int    `yaml:"save_interval" json:"save_interval"` // 秒
}

// NotificationConfig 通知处理器配置
type NotificationConfig struct {
	Enabled            bool `yaml:"enabled" json:"enabled"`                           // 是否启用通知
	ShowInWindows      bool `yaml:"show_in_windows" json:"show_in_windows"`           // Windows环境是否显示系统通知
	UseDingTalkInLinux bool `yaml:"use_dingtalk_in_linux" json:"use_dingtalk_in_linux"` // Linux环境是否使用钉钉推送
	MaxContentLength   int  `yaml:"max_content_length" json:"max_content_length"`     // 通知内容最大长度
}

// LoadConfig 从文件加载配置
func LoadConfig(configPath string) (*Config, error) {
	// 默认配置
	config := &Config{
		MQTT: MQTTConfig{
			Broker:     getEnv("MQTT_BROKER", "localhost"),
			Port:       getEnvAsInt("MQTT_PORT", 1883),
			ClientID:   getEnv("MQTT_CLIENT_ID", "android-sms-client"),
			Username:   getEnv("MQTT_USERNAME", ""),
			Password:   getEnv("MQTT_PASSWORD", ""),
			Topic:      getEnv("MQTT_TOPIC", "sms/messages"),
			QoS:        getEnvAsInt("MQTT_QOS", 0),
			UseTLS:     getEnvAsBool("MQTT_USE_TLS", false),
			SkipVerify: getEnvAsBool("MQTT_SKIP_VERIFY", false),
		},
		Handlers: HandlersConfig{
			VerificationCode: VerificationCodeConfig{
				Enabled:    true,
				Clipboard:  true,
			},
			Logger: LoggerConfig{
				Enabled:    true,
				Directory:  "logs",
				JSONFormat: false,
			},
			Statistics: StatisticsConfig{
				Enabled:      true,
				Directory:    "stats",
				SaveInterval: 300, // 5分钟
			},
			Notification: NotificationConfig{
				Enabled:            getEnvAsBool("NOTIFICATION_ENABLED", true),
				ShowInWindows:      getEnvAsBool("NOTIFICATION_SHOW_IN_WINDOWS", true),
				UseDingTalkInLinux: getEnvAsBool("NOTIFICATION_USE_DINGTALK_IN_LINUX", true),
				MaxContentLength:   getEnvAsInt("NOTIFICATION_MAX_CONTENT_LENGTH", 100),
			},
		},
		DingTalk: DingTalkConfig{
			Enabled:    getEnvAsBool("DINGTALK_ENABLED", false),
			AccessToken: getEnv("DINGTALK_ACCESS_TOKEN", ""),
			Secret:     getEnv("DINGTALK_SECRET", ""),
			AtMobiles:  getEnvAsStringSlice("DINGTALK_AT_MOBILES", []string{}),
			IsAtAll:    getEnvAsBool("DINGTALK_IS_AT_ALL", false),
		},
		Web: WebConfig{
			Enabled: getEnvAsBool("WEB_ENABLED", true),
			Port:    getEnvAsInt("WEB_PORT", 18081),
			Host:    getEnv("WEB_HOST", "0.0.0.0"),
			Auth: AuthConfig{
				Enabled:  getEnvAsBool("WEB_AUTH_ENABLED", true),
				Username: getEnv("WEB_AUTH_USERNAME", "admin"),
				Password: getEnv("WEB_AUTH_PASSWORD", "admin123"),
			},
		},
		Database: DatabaseConfig{
			Enabled:   getEnvAsBool("DATABASE_ENABLED", true),
			Directory: getEnv("DATABASE_DIRECTORY", "data"),
		},
	}

	// 如果提供了配置文件路径，从文件加载配置
	if configPath != "" {
		file, err := os.ReadFile(configPath)
		if err != nil {
			return nil, fmt.Errorf("读取配置文件失败: %v", err)
		}

		// 根据文件扩展名决定解析方式
		ext := strings.ToLower(filepath.Ext(configPath))
		if ext == ".yaml" || ext == ".yml" {
			if err := yaml.Unmarshal(file, config); err != nil {
				return nil, fmt.Errorf("解析YAML配置文件失败: %v", err)
			}
		} else {
			return nil, fmt.Errorf("不支持的配置文件格式: %s", ext)
		}
	}

	return config, nil
}

// SaveConfig 保存配置到文件
func SaveConfig(config *Config, configPath string) error {
	var data []byte
	var err error

	// 根据文件扩展名决定序列化方式
	ext := strings.ToLower(filepath.Ext(configPath))
	if ext == ".yaml" || ext == ".yml" {
		data, err = yaml.Marshal(config)
		if err != nil {
			return fmt.Errorf("序列化YAML配置失败: %v", err)
		}
	} else {
		return fmt.Errorf("不支持的配置文件格式: %s", ext)
	}

	if err := os.WriteFile(configPath, data, 0644); err != nil {
		return fmt.Errorf("写入配置文件失败: %v", err)
	}

	return nil
}

// getEnv 获取环境变量，如果不存在则返回默认值
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvAsInt 获取环境变量并转换为整数
func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// getEnvAsBool 获取环境变量并转换为布尔值
func getEnvAsBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue
}

// getEnvAsStringSlice 获取环境变量并转换为字符串切片
func getEnvAsStringSlice(key string, defaultValue []string) []string {
	if value := os.Getenv(key); value != "" {
		return strings.Split(value, ",")
	}
	return defaultValue
}

// ResolveRelativePaths 将相对路径解析为基于安装目录的绝对路径
func (c *Config) ResolveRelativePaths(installRoot string) {
	// 解析日志目录
	if !filepath.IsAbs(c.Handlers.Logger.Directory) {
		c.Handlers.Logger.Directory = filepath.Join(installRoot, c.Handlers.Logger.Directory)
	}
	// 解析统计目录
	if !filepath.IsAbs(c.Handlers.Statistics.Directory) {
		c.Handlers.Statistics.Directory = filepath.Join(installRoot, c.Handlers.Statistics.Directory)
	}
	// 解析数据库目录
	if !filepath.IsAbs(c.Database.Directory) {
		c.Database.Directory = filepath.Join(installRoot, c.Database.Directory)
	}
}