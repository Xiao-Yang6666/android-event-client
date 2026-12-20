# Android SMS Client

一个基于Go语言开发的Android短信转发和管理系统，支持通过MQTT接收Android设备的短信，并提供Web管理界面。

## ✨ 主要特性

- 📱 **MQTT消息接收** - 通过MQTT协议接收来自Android设备的短信
- 🌐 **Web管理界面** - 现代化的Vue3 + Element Plus管理界面
- 📊 **数据统计** - 消息统计、趋势分析、图表展示
- 📝 **日志查看** - 实时日志推送、历史日志浏览
- 🔔 **多种通知方式**
  - 钉钉机器人推送
  - Windows系统通知
  - 剪贴板自动复制验证码
- 💾 **SQLite数据库** - 本地存储消息和统计数据
- 🖥️ **多种运行模式**
  - 服务器模式（纯后台服务）
  - GUI模式（Wails桌面应用）
- 🔧 **灵活配置** - YAML配置文件，支持热更新

## 📁 项目结构

```
android-event-client/
├── cmd/                    # 命令行入口
│   ├── server/            # 服务器版本（后台服务）
│   │   └── main.go
│   └── gui/               # GUI桌面版本（Wails）
│       ├── main.go
│       └── desktop/       # 桌面应用相关代码
├── internal/              # 私有应用代码
│   ├── app/              # 应用核心逻辑
│   ├── database/         # 数据库操作
│   ├── handlers/         # 消息处理器
│   ├── message/          # 消息模型
│   ├── mqtt/             # MQTT客户端
│   └── web/              # Web服务器
├── pkg/                   # 可导出的库代码
│   └── utils/            # 工具函数
├── web/                   # Web前端
│   ├── frontend/         # 前端源码（Vue3）
│   └── dist/            # 前端构建产物
├── configs/              # 配置文件
│   ├── config.yaml       # 主配置文件
│   └── config.go         # 配置解析代码
├── scripts/              # 构建和部署脚本
│   ├── build_with_web.bat          # 构建（含Web界面）
│   ├── build_windows_installer.bat # Windows安装程序构建
│   ├── android-sms-client.iss      # Inno Setup脚本
│   └── android-sms-client.service  # Linux服务配置
├── docs/                 # 文档
│   ├── WEB_UI_QUICK_START.md      # Web界面快速开始
│   └── BUILD_SUMMARY.md           # 构建总结
├── go.mod                # Go模块定义
├── go.sum                # Go依赖锁定
├── Makefile             # Make构建脚本
├── wails.json           # Wails配置
└── README.md            # 本文件
```

## 🚀 快速开始

### 前置要求

- Go 1.24.0 或更高版本
- Node.js 和 npm（用于构建Web前端）
- （可选）Inno Setup 6（用于构建Windows安装程序）

### 安装

1. **克隆仓库**
```bash
git clone <repository-url>
cd android-event-client
```

2. **安装依赖**
```bash
# Go依赖
go mod download

# 前端依赖
cd web/frontend
npm install
cd ../..
```

### 构建

#### Windows用户

**构建服务器版本（包含Web界面）：**
```cmd
scripts\build_with_web.bat
```

**构建Windows安装程序：**
```cmd
scripts\build_windows_installer.bat
```

#### Linux用户

**使用Makefile构建：**
```bash
make build
```

**构建特定平台：**
```bash
make windows  # Windows版本
make linux    # Linux版本
```

### 运行

#### 服务器模式

```bash
# Windows
.\build\bin\android-sms-client.exe

# Linux
./android-sms-client
```

#### 访问Web界面

启动后，浏览器会自动打开 http://localhost:18081

- 默认用户名: `admin`
- 默认密码: `admin123`

> ⚠️ **首次使用请立即修改默认密码！**

## ⚙️ 配置

配置文件位于 `configs/config.yaml`，主要配置项：

### MQTT配置
```yaml
mqtt:
  broker: "tcp://localhost:1883"
  username: "your-username"
  password: "your-password"
  client_id: "android-sms-client"
  topic: "android/sms/#"
```

### Web服务配置
```yaml
web:
  enabled: true
  host: "0.0.0.0"    # 0.0.0.0 允许局域网访问
  port: 18081
  username: "admin"
  password: "admin123"
```

### 钉钉推送配置
```yaml
dingtalk:
  enabled: false
  access_token: "your-access-token"
  secret: "your-secret"
```

### 处理器配置
```yaml
handlers:
  - name: "database"
    enabled: true
  - name: "notification"
    enabled: true
  - name: "clipboard"
    enabled: true
  - name: "dingtalk"
    enabled: false
```

## 📚 文档

- [Web界面快速开始](docs/WEB_UI_QUICK_START.md)
- [构建总结](docs/BUILD_SUMMARY.md)

## 🔧 开发

### 项目技术栈

**后端：**
- Go 1.24.0
- Gin Web框架
- MQTT (Paho)
- SQLite (modernc.org/sqlite)
- Wails v2（桌面应用框架）

**前端：**
- Vue 3
- Element Plus
- ECharts
- Vite
- Pinia (状态管理)

### 开发模式

**启动前端开发服务器：**
```bash
cd web/frontend
npm run dev
```

**启动后端：**
```bash
go run ./cmd/server
```

### 运行测试

```bash
make test
```

## 📦 部署

### Windows安装程序

使用 `scripts\build_windows_installer.bat` 构建Windows安装程序，会生成：
- `dist/AndroidSMSClient-Setup.exe` - 完整的安装程序

安装程序特性：
- ✅ 图形化安装向导
- ✅ 自定义安装路径
- ✅ 自动创建快捷方式
- ✅ 支持静默安装
- ✅ 完整的卸载功能

### Linux服务

使用systemd服务：

```bash
# 复制服务文件
sudo cp scripts/android-sms-client.service /etc/systemd/system/

# 编辑服务文件，修改路径
sudo nano /etc/systemd/system/android-sms-client.service

# 启动服务
sudo systemctl start android-sms-client
sudo systemctl enable android-sms-client
```

## 🤝 贡献

欢迎提交Issue和Pull Request！

## 📄 许可

[MITNC-1.0](LICENSE) - 详见 LICENSE 文件

## 🙏 致谢

感谢以下开源项目：
- [Gin](https://github.com/gin-gonic/gin)
- [Wails](https://wails.io/)
- [Vue.js](https://vuejs.org/)
- [Element Plus](https://element-plus.org/)
- [Paho MQTT](https://github.com/eclipse/paho.mqtt.golang)

## 📮 联系方式

如有问题或建议，请提交Issue或联系：
- 项目地址: [GitHub Repository URL]
- 问题反馈: [Issues URL]

---

⭐ 如果这个项目对你有帮助，请给它一个星标！

