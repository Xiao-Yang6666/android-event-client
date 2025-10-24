package mqtt

import (
	"crypto/tls"
	"fmt"
	"log"
	"sync"
	"time"

	"android-event-client/configs"
	"android-event-client/internal/handlers"
	"android-event-client/internal/message"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// Client MQTT客户端
type Client struct {
	config       *configs.Config
	client       mqtt.Client
	registry     *handlers.Registry
	isSubscribed bool         // 订阅状态
	mu           sync.RWMutex // 保护订阅状态的互斥锁
}

// NewClient 创建新的MQTT客户端
func NewClient(config *configs.Config) *Client {
	return &Client{
		config:       config,
		registry:     handlers.NewRegistry(),
		isSubscribed: false,
	}
}

// AddHandler 添加消息处理器
func (c *Client) AddHandler(handler message.Handler) error {
	return c.registry.Register(handler)
}

// subscribeWithRetry 订阅主题，带重试机制
func (c *Client) subscribeWithRetry(client mqtt.Client, maxRetries int, retryInterval time.Duration) error {
	topic := c.config.MQTT.Topic
	qos := byte(c.config.MQTT.QoS)

	for i := 0; i < maxRetries; i++ {
		if i > 0 {
			log.Printf("正在进行第 %d 次订阅重试...", i)
			time.Sleep(retryInterval)
		}

		token := client.Subscribe(topic, qos, c.messageHandler)
		if token.WaitTimeout(10*time.Second) && token.Error() != nil {
			log.Printf("订阅主题失败 (尝试 %d/%d): %v", i+1, maxRetries, token.Error())
			continue
		}

		// 订阅成功
		c.mu.Lock()
		c.isSubscribed = true
		c.mu.Unlock()
		log.Printf("成功订阅主题: %s (QoS: %d)", topic, qos)
		return nil
	}

	return fmt.Errorf("订阅主题失败，已重试 %d 次", maxRetries)
}

// setSubscribed 设置订阅状态
func (c *Client) setSubscribed(subscribed bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.isSubscribed = subscribed
}

// IsSubscribed 获取订阅状态
func (c *Client) IsSubscribed() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.isSubscribed
}

// IsConnected 获取连接状态
func (c *Client) IsConnected() bool {
	if c.client == nil {
		return false
	}
	return c.client.IsConnected()
}

// Connect 连接到MQTT服务器
func (c *Client) Connect() error {
	// 创建MQTT客户端选项
	opts := mqtt.NewClientOptions()

	// 根据是否使用TLS选择协议
	var protocol string
	if c.config.MQTT.UseTLS {
		protocol = "ssl"
		// 配置TLS
		tlsConfig := &tls.Config{
			InsecureSkipVerify: c.config.MQTT.SkipVerify,
			MinVersion:         tls.VersionTLS12, // 确保使用TLS 1.2或更高版本
		}
		opts.SetTLSConfig(tlsConfig)
		if c.config.MQTT.SkipVerify {
			log.Println("已启用TLS连接（跳过证书验证）")
		} else {
			log.Println("已启用TLS连接")
		}
	} else {
		protocol = "tcp"
	}

	broker := fmt.Sprintf("%s://%s:%d", protocol, c.config.MQTT.Broker, c.config.MQTT.Port)
	opts.AddBroker(broker)

	// 使用唯一的ClientID，避免多个客户端连接冲突
	uniqueClientID := fmt.Sprintf("%s-%d", c.config.MQTT.ClientID, time.Now().UnixNano())
	opts.SetClientID(uniqueClientID)
	log.Printf("使用ClientID: %s", uniqueClientID)

	if c.config.MQTT.Username != "" {
		opts.SetUsername(c.config.MQTT.Username)
		opts.SetPassword(c.config.MQTT.Password)
		log.Printf("使用认证信息: 用户名=%s", c.config.MQTT.Username)
	}

	// 设置连接回调
	opts.SetOnConnectHandler(func(client mqtt.Client) {
		log.Printf("已连接到MQTT服务器: %s", broker)
		// 使用重试机制订阅主题
		if err := c.subscribeWithRetry(client, 5, 2*time.Second); err != nil {
			log.Printf("订阅主题失败（已尝试多次重试）: %v", err)
			log.Printf("警告: 客户端已连接但未成功订阅，将无法接收消息！")
		}
	})

	// 设置连接丢失回调
	opts.SetConnectionLostHandler(func(client mqtt.Client, err error) {
		// 更新订阅状态
		c.setSubscribed(false)
		log.Printf("⚠️ MQTT连接丢失: %v", err)
		log.Printf("连接状态: IsConnected=%v, IsSubscribed=%v", client.IsConnected(), c.IsSubscribed())
		log.Printf("自动重连已启用，客户端将尝试重新连接...")
	})

	// 设置重连间隔 - 增加最大重连间隔以应对长时间网络中断
	opts.SetAutoReconnect(true)
	opts.SetMaxReconnectInterval(5 * time.Minute)
	opts.SetConnectRetry(true)
	opts.SetConnectRetryInterval(10 * time.Second)

	// 设置保持连接 - 使用更短的心跳间隔以适应服务器超时限制
	opts.SetKeepAlive(20 * time.Second)   // 缩短为20秒，避免被服务器或中间设备超时断开
	opts.SetPingTimeout(10 * time.Second) // 10秒内必须收到响应
	opts.SetWriteTimeout(10 * time.Second)
	opts.SetConnectTimeout(30 * time.Second)

	// 设置清理会话 - 保持为true，但通过OnConnectHandler确保重连后重新订阅
	opts.SetCleanSession(true)

	// 设置订单模式 - 确保消息按顺序处理
	opts.SetOrderMatters(false) // 允许并发处理提高性能

	// 创建客户端
	c.client = mqtt.NewClient(opts)

	// 连接到服务器
	log.Printf("正在连接到MQTT服务器: %s", broker)
	token := c.client.Connect()
	if token.WaitTimeout(30*time.Second) && token.Error() != nil {
		return fmt.Errorf("连接到MQTT服务器失败: %v", token.Error())
	}

	return nil
}

// Disconnect 断开连接
func (c *Client) Disconnect() {
	if c.client != nil && c.client.IsConnected() {
		c.client.Disconnect(250)
		log.Println("已断开MQTT连接")
	}
}

// messageHandler 消息处理函数
func (c *Client) messageHandler(client mqtt.Client, msg mqtt.Message) {
	log.Printf("收到消息: %s", msg.Topic())

	// 解析消息
	smsMsg, err := message.ParseMessage(msg.Payload())
	if err != nil {
		log.Printf("解析消息失败: %v", err)
		return
	}

	// 并行处理消息
	results := c.registry.HandleMessage(smsMsg)

	// 处理结果
	for _, result := range results {
		if result.Error != nil {
			log.Printf("处理器 %s 处理消息失败: %v", result.HandlerName, result.Error)
		}
	}
}
