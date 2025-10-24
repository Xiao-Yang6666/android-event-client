package utils

import (
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/CatchZeng/dingtalk/pkg/dingtalk"
	"android-event-client/configs"
)

// DingTalkClient 钉钉客户端
type DingTalkClient struct {
	config     *configs.DingTalkConfig
	client     *dingtalk.Client
	initialized bool
	mu         sync.Mutex
}

var (
	dingTalkClient *DingTalkClient
	once           sync.Once
)

// GetDingTalkClient 获取钉钉客户端单例
func GetDingTalkClient(config *configs.DingTalkConfig) *DingTalkClient {
	once.Do(func() {
		dingTalkClient = &DingTalkClient{
			config:     config,
			initialized: false,
		}
	})
	return dingTalkClient
}

// Init 初始化钉钉客户端
func (d *DingTalkClient) Init() error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.initialized {
		return nil
	}

	if !d.config.Enabled {
		return fmt.Errorf("钉钉推送未启用")
	}

	if d.config.AccessToken == "" {
		return fmt.Errorf("钉钉AccessToken未配置")
	}

	// 创建钉钉客户端
	if d.config.Secret != "" {
		// 使用加签方式
		d.client = dingtalk.NewClient(d.config.AccessToken, d.config.Secret)
	} else {
		// 不使用加签
		d.client = dingtalk.NewClient(d.config.AccessToken, "")
	}

	d.initialized = true
	log.Println("钉钉客户端初始化成功")
	return nil
}

// SendTextMessage 发送文本消息
func (d *DingTalkClient) SendTextMessage(content string) error {
	if err := d.checkInit(); err != nil {
		return err
	}

	// 创建文本消息
	textMsg := dingtalk.NewTextMessage().
		SetContent(content)
	
	// 设置@人员
	if len(d.config.AtMobiles) > 0 || d.config.IsAtAll {
		textMsg.SetAt(d.config.AtMobiles, d.config.IsAtAll)
	}

	// 发送消息
	_, resp, err := d.client.Send(textMsg)
	if err != nil {
		return fmt.Errorf("发送钉钉消息失败: %v", err)
	}

	if resp.ErrCode != 0 {
		return fmt.Errorf("钉钉消息发送失败: %s", resp.ErrMsg)
	}

	log.Printf("钉钉消息发送成功: %s", resp.ErrMsg)
	return nil
}

// SendMarkdownMessage 发送Markdown消息
func (d *DingTalkClient) SendMarkdownMessage(title, content string) error {
	if err := d.checkInit(); err != nil {
		return err
	}

	// 创建Markdown消息
	markdownMsg := dingtalk.NewMarkdownMessage().
		SetMarkdown(title, content)
	
	// 设置@人员
	if len(d.config.AtMobiles) > 0 || d.config.IsAtAll {
		markdownMsg.SetAt(d.config.AtMobiles, d.config.IsAtAll)
	}

	// 发送消息
	_, resp, err := d.client.Send(markdownMsg)
	if err != nil {
		return fmt.Errorf("发送钉钉消息失败: %v", err)
	}

	if resp.ErrCode != 0 {
		return fmt.Errorf("钉钉消息发送失败: %s", resp.ErrMsg)
	}

	log.Printf("钉钉消息发送成功: %s", resp.ErrMsg)
	return nil
}

// SendVerificationCodeMessage 发送验证码消息
func (d *DingTalkClient) SendVerificationCodeMessage(sender, code, content string) error {
	if err := d.checkInit(); err != nil {
		return err
	}

	// 创建Markdown消息
	title := fmt.Sprintf("收到验证码: %s", code)
	markdownContent := fmt.Sprintf("### 收到新验证码\n\n" +
		"**发送方**: %s\n\n" +
		"**验证码**: %s\n\n" +
		"**内容**: %s\n\n" +
		"**时间**: %s\n\n",
		sender, code, content, FormatTimestamp(time.Now()))
	
	return d.SendMarkdownMessage(title, markdownContent)
}

// checkInit 检查是否已初始化
func (d *DingTalkClient) checkInit() error {
	if !d.initialized {
		return d.Init()
	}
	return nil
}

// SendDingTalkMessage 发送钉钉消息（独立函数，用于Web API等场景）
func SendDingTalkMessage(accessToken, secret, message string, atMobiles []string, isAtAll bool) error {
	// 创建钉钉客户端
	var client *dingtalk.Client
	if secret != "" {
		client = dingtalk.NewClient(accessToken, secret)
	} else {
		client = dingtalk.NewClient(accessToken, "")
	}

	// 创建文本消息
	textMsg := dingtalk.NewTextMessage().
		SetContent(message)

	// 设置@人员
	if len(atMobiles) > 0 || isAtAll {
		textMsg.SetAt(atMobiles, isAtAll)
	}

	// 发送消息
	_, resp, err := client.Send(textMsg)
	if err != nil {
		return fmt.Errorf("发送钉钉消息失败: %v", err)
	}

	if resp.ErrCode != 0 {
		return fmt.Errorf("钉钉消息发送失败: %s", resp.ErrMsg)
	}

	log.Printf("钉钉消息发送成功")
	return nil
}