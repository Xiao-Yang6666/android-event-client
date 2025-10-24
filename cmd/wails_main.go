// +build wails

package main

import (
	"embed"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"android-event-client/internal/app"
	"android-event-client/internal/desktop"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:web/dist
var assets embed.FS

var (
	configPath string
)

func init() {
	flag.StringVar(&configPath, "config", "configs/config.yaml", "配置文件路径")
	showVer := flag.Bool("version", false, "显示版本号")
	flag.Parse()

	if *showVer {
		fmt.Println("Android SMS Client v1.0.0")
		os.Exit(0)
	}

	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)
}

func main() {
	log.Println("Android SMS Client (Wails模式) 启动中...")

	// 获取可执行文件所在目录
	exePath, err := os.Executable()
	if err != nil {
		log.Fatalf("获取可执行文件路径失败: %v", err)
	}
	exeDir := filepath.Dir(exePath)

	// 如果配置路径是相对路径，转换为基于exe父目录的绝对路径
	if !filepath.IsAbs(configPath) {
		installRoot := filepath.Dir(exeDir)
		configPath = filepath.Join(installRoot, configPath)
		log.Printf("配置文件路径: %s", configPath)
	}

	// 创建应用程序实例
	application, err := app.NewApp(configPath)
	if err != nil {
		log.Fatalf("初始化应用程序失败: %v", err)
	}

	// 启动后台服务
	go func() {
		if err := application.Run(); err != nil {
			log.Fatalf("运行应用程序失败: %v", err)
		}
	}()

	// 获取Web服务URL
	webURL := fmt.Sprintf("http://localhost:%d", application.GetConfig().Web.Port)

	// 创建Wails应用包装器
	wailsApp := desktop.NewWailsApp(application, webURL)

	// 创建Wails应用
	err = wails.Run(&options.App{
		Title:  "Android SMS Client",
		Width:  1200,
		Height: 800,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 255, G: 255, B: 255, A: 1},
		OnStartup:        wailsApp.Startup,
		OnShutdown:       wailsApp.Shutdown,
		OnDomReady:       wailsApp.DomReady,
		Bind: []interface{}{
			wailsApp,
		},
		Windows: &windows.Options{
			WebviewIsTransparent: false,
			WindowIsTranslucent:  false,
			DisableWindowIcon:    false,
		},
	})

	if err != nil {
		log.Fatalf("启动Wails应用失败: %v", err)
	}
}

