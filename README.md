# Android SMS Client

这是一个用于接收和处理Android短信的客户端程序。

## 项目结构

```
android-event-client/
├── configs/            # 配置文件目录
│   ├── config.go
│   └── config.yaml
├── internal/           # 内部包
│   ├── app/            # 应用程序核心
│   ├── handlers/       # 事件处理器
│   ├── message/        # 消息处理
│   └── mqtt/           # MQTT客户端
├── pkg/                # 公共包
│   └── utils/          # 工具函数
├── scripts/            # 脚本文件
├── release/            # 发布目录
├── build_windows_silent.bat  # Windows打包脚本
├── go.mod              # Go模块文件
└── main.go             # 程序入口
```

## 编译和运行

### Windows

1. 运行打包脚本生成后台运行版本：

```
build_windows_silent.bat
```

2. 打包完成后，进入release目录：
   - 运行`run.bat`启动程序（后台运行，无黑窗口）
   - 运行`stop.bat`停止程序

### Linux

使用脚本目录中的脚本进行编译和安装：

```
cd scripts
./build.sh
./install_service.sh
```

## 配置

配置文件位于`configs/config.yaml`，请根据需要修改。