// +build wails

package desktop

import (
	"context"
	"fmt"
	"log"

	"android-event-client/internal/app"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// WailsApp Wails桌面应用包装器
type WailsApp struct {
	ctx       context.Context
	app       *app.App
	webURL    string
}

// NewWailsApp 创建Wails应用
func NewWailsApp(application *app.App, webURL string) *WailsApp {
	return &WailsApp{
		app:    application,
		webURL: webURL,
	}
}

// Startup Wails启动回调
func (w *WailsApp) Startup(ctx context.Context) {
	w.ctx = ctx
	log.Println("Wails应用启动")
}

// Shutdown Wails关闭回调
func (w *WailsApp) Shutdown(ctx context.Context) {
	log.Println("Wails应用关闭")
	if w.app != nil {
		w.app.Shutdown()
	}
}

// DomReady DOM加载完成回调
func (w *WailsApp) DomReady(ctx context.Context) {
	log.Println("Wails DOM已就绪")
}

// GetWebURL 获取Web服务URL
func (w *WailsApp) GetWebURL() string {
	return w.webURL
}

// ShowMainWindow 显示主窗口
func (w *WailsApp) ShowMainWindow() {
	if w.ctx != nil {
		runtime.WindowShow(w.ctx)
	}
}

// HideMainWindow 隐藏主窗口
func (w *WailsApp) HideMainWindow() {
	if w.ctx != nil {
		runtime.WindowHide(w.ctx)
	}
}

// QuitApp 退出应用
func (w *WailsApp) QuitApp() {
	if w.ctx != nil {
		runtime.Quit(w.ctx)
	}
}

// ShowMessage 显示消息对话框
func (w *WailsApp) ShowMessage(title, message string) {
	if w.ctx != nil {
		_, err := runtime.MessageDialog(w.ctx, runtime.MessageDialogOptions{
			Type:    runtime.InfoDialog,
			Title:   title,
			Message: message,
		})
		if err != nil {
			log.Printf("显示消息对话框失败: %v", err)
		}
	}
}

// GetSystemInfo 获取系统信息
func (w *WailsApp) GetSystemInfo() map[string]interface{} {
	return map[string]interface{}{
		"web_url":        w.webURL,
		"mqtt_connected": w.app != nil,
		"version":        "1.0.0",
	}
}

// Greet 示例方法：问候
func (w *WailsApp) Greet(name string) string {
	return fmt.Sprintf("Hello %s, Android SMS Client is running!", name)
}

