package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"runtime"

	"android-event-client/internal/app"
	"android-event-client/pkg/utils"
)

var (
	configPath string
)

func init() {
	// 解析命令行参数
	flag.StringVar(&configPath, "config", "configs/config.yaml", "配置文件路径")

	// 显示版本号
	showVer := flag.Bool("version", false, "显示版本号")
	flag.Parse()

	if *showVer {
		fmt.Println("Android SMS Client v1.0.0")
		os.Exit(0)
	}

	// 配置日志
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)
}

var (
	application *app.App
)

func main() {
	log.Println("Android SMS Client 启动中...")
	log.Printf("配置文件路径: %s", configPath)

	// 检查并终止已存在的进程
	if err := utils.CheckAndKillExistingProcess(); err != nil {
		log.Printf("检查已存在进程时出错: %v", err)
	}

	// 创建应用程序实例
	var err error
	application, err = app.NewApp(configPath)
	if err != nil {
		log.Fatalf("初始化应用程序失败: %v", err)
	}

	// 运行应用程序（非阻塞）
	if err := application.Run(); err != nil {
		log.Fatalf("运行应用程序失败: %v", err)
	}

	// 如果是Windows系统，启动系统托盘
	if runtime.GOOS == "windows" {
		log.Println("启动系统托盘...")
		webPort := application.GetConfig().Web.Port
		trayManager := utils.NewTrayManager(webPort, func() {
			application.Shutdown()
		})
		// systray.Run() 会阻塞主线程，直到用户退出
		trayManager.Run()
	} else {
		// 非Windows系统，使用原来的等待中断方式
		select {}
	}
}
