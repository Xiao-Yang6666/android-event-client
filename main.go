package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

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

func main() {
	log.Println("Android SMS Client 启动中...")
	
	// 获取可执行文件所在目录
	exePath, err := os.Executable()
	if err != nil {
		log.Fatalf("获取可执行文件路径失败: %v", err)
	}
	exeDir := filepath.Dir(exePath)
	
	// 如果配置路径是相对路径，转换为基于 exe 父目录的绝对路径
	if !filepath.IsAbs(configPath) {
		// exe 在 bin/ 下，父目录是安装根目录
		installRoot := filepath.Dir(exeDir)
		configPath = filepath.Join(installRoot, configPath)
		log.Printf("配置文件路径: %s", configPath)
	}
	
	// 检查并终止已存在的进程
	if err := utils.CheckAndKillExistingProcess(); err != nil {
		log.Printf("检查已存在进程时出错: %v", err)
	}

	// 创建应用程序实例
	application, err := app.NewApp(configPath)
	if err != nil {
		log.Fatalf("初始化应用程序失败: %v", err)
	}

	// 运行应用程序
	if err := application.Run(); err != nil {
		log.Fatalf("运行应用程序失败: %v", err)
	}
}