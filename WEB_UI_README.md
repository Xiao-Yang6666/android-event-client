# Web管理界面使用指南

Android SMS Client现已集成Web管理界面，提供可视化的配置管理、日志查看、统计报表等功能。

## 功能特性

### 1. 核心功能
- ✅ **可视化配置管理** - 通过Web界面编辑YAML配置
- ✅ **实时日志查看** - WebSocket实时推送新消息
- ✅ **统计报表** - 图表展示消息统计数据
- ✅ **测试工具** - 钉钉推送和MQTT连接测试
- ✅ **系统监控** - 实时显示系统状态和运行信息

### 2. 平台支持
- **Windows** - 自动打开浏览器访问Web界面
- **Linux** - 自动打开浏览器访问Web界面  
- **可选Wails模式** - Windows桌面应用（需单独构建）

## 快速开始

### 方式一：标准模式（推荐）

#### 1. 构建前端和后端

**Windows:**
```cmd
scripts\build_with_web.bat
```

**Linux/Mac:**
```bash
bash scripts/build_with_web.sh
```

#### 2. 运行应用

**Windows:**
```cmd
.\build\bin\android-sms-client.exe
```

**Linux/Mac:**
```bash
./build/bin/android-sms-client
```

#### 3. 访问Web界面

应用启动后会自动打开浏览器，访问：
```
http://localhost:18081
```

默认登录账号：
- 用户名: `admin`
- 密码: `admin123`

⚠️ **首次登录后请立即修改默认密码！**

### 方式二：Wails桌面模式（可选，仅Windows）

#### 前置要求
- 安装 [Wails CLI](https://wails.io/docs/gettingstarted/installation)
- 安装 Node.js 和 npm

#### 构建步骤

1. 安装Wails CLI:
```cmd
go install github.com/wailsapp/wails/v2/cmd/wails@latest
```

2. 构建Wails应用:
```cmd
wails build -tags wails -o android-sms-client-desktop.exe cmd/wails_main.go
```

3. 运行桌面应用:
```cmd
.\android-sms-client-desktop.exe
```

## 配置说明

### Web服务器配置

在 `configs/config.yaml` 中添加或修改：

```yaml
web:
  enabled: true                # 是否启用Web服务
  port: 18081                  # 监听端口
  host: "0.0.0.0"             # 监听地址（0.0.0.0允许局域网访问）
  auth:
    enabled: true              # 是否启用认证
    username: "admin"          # 登录用户名
    password: "admin123"       # 登录密码
```

### 配置说明

| 配置项 | 说明 | 默认值 |
|--------|------|--------|
| `web.enabled` | 是否启用Web服务 | `true` |
| `web.port` | Web服务监听端口 | `18081` |
| `web.host` | 监听地址 | `0.0.0.0` |
| `web.auth.enabled` | 是否启用认证 | `true` |
| `web.auth.username` | 登录用户名 | `admin` |
| `web.auth.password` | 登录密码 | `admin123` |

**监听地址说明：**
- `0.0.0.0` - 允许局域网内其他设备访问
- `127.0.0.1` - 仅允许本机访问

## Web界面功能

### 1. 仪表盘
- 系统状态概览
- 总消息数、验证码数统计
- MQTT连接状态
- 系统运行时长
- 实时消息流

### 2. 配置管理
- MQTT配置（Broker、端口、认证等）
- 处理器配置（验证码、日志、统计、通知）
- 钉钉机器人配置
- Web服务配置
- 一键保存配置

### 3. 日志查看
- 按日期浏览历史日志
- 实时日志流（WebSocket）
- 支持JSON和文本格式
- 日志文件大小显示

### 4. 统计报表
- 消息类型分布（饼图）
- 小时分布（柱状图）
- TOP 10 发送方（横向柱状图）
- 每日消息趋势（折线图）

### 5. 工具测试
- 钉钉推送测试
- MQTT连接测试
- 配置验证

## API接口文档

### 认证接口

#### POST /api/login
登录获取Token

**请求体：**
```json
{
  "username": "admin",
  "password": "admin123"
}
```

**响应：**
```json
{
  "token": "xxxxxxxx",
  "expires_in": 86400
}
```

### 配置接口

#### GET /api/config
获取当前配置

**响应：**
```json
{
  "config": {
    "mqtt": {...},
    "handlers": {...},
    "dingtalk": {...},
    "web": {...}
  }
}
```

#### POST /api/config
保存配置

**请求体：** 完整的配置对象

### 日志接口

#### GET /api/logs
获取日志文件列表

**响应：**
```json
{
  "logs": [
    {
      "name": "sms_2024-01-01.log",
      "date": "2024-01-01",
      "size": 12345,
      "time": "2024-01-01T12:00:00Z"
    }
  ]
}
```

#### GET /api/logs/:date
获取指定日期的日志内容

**参数：**
- `date`: 日期（格式：YYYY-MM-DD）

**响应：**
```json
{
  "date": "2024-01-01",
  "content": "日志内容...",
  "format": "text"
}
```

### 统计接口

#### GET /api/stats
获取统计数据

**响应：**
```json
{
  "stats": {
    "total_messages": 1000,
    "verification_codes": 200,
    "messages_by_type": {...},
    "messages_by_sender": {...},
    "top_senders": [...],
    "hourly_distribution": {...},
    "daily_stats": {...},
    "last_updated": "2024-01-01T12:00:00Z"
  }
}
```

### 测试接口

#### POST /api/test/dingtalk
测试钉钉推送

**请求体：**
```json
{
  "message": "测试消息"
}
```

#### POST /api/test/mqtt
测试MQTT连接

**请求体：**
```json
{
  "broker": "localhost",
  "port": 1883,
  "username": "user",
  "password": "pass"
}
```

### 系统接口

#### GET /api/system/status
获取系统状态

**响应：**
```json
{
  "status": {
    "version": "1.0.0",
    "go_version": "go1.23",
    "os": "windows",
    "arch": "amd64",
    "uptime": 3600,
    "mqtt_connected": true,
    "memory_usage": 50,
    "num_goroutine": 10
  }
}
```

### WebSocket接口

#### WS /api/ws/logs
实时日志流

连接后自动推送新消息：
```json
{
  "sender": "发送方",
  "type": "消息类型",
  "content": "消息内容",
  "timestamp": "2024-01-01T12:00:00Z"
}
```

## 前端开发

### 开发模式

1. 启动后端服务:
```bash
go run main.go
```

2. 启动前端开发服务器:
```bash
cd web/frontend
npm install
npm run dev
```

3. 访问开发服务器: http://localhost:3000

### 技术栈
- Vue 3 + Vite
- Element Plus UI组件库
- Vue Router路由管理
- Pinia状态管理
- Axios HTTP客户端
- ECharts图表库

### 项目结构
```
web/frontend/
├── src/
│   ├── api/           # API接口封装
│   ├── layout/        # 布局组件
│   ├── router/        # 路由配置
│   ├── stores/        # 状态管理
│   ├── views/         # 页面组件
│   ├── App.vue        # 根组件
│   └── main.js        # 入口文件
├── index.html
├── package.json
└── vite.config.js
```

## 常见问题

### 1. Web界面无法访问

**检查项：**
- 确认Web服务是否启用（`web.enabled: true`）
- 检查端口是否被占用
- 查看应用日志中的错误信息
- 检查防火墙设置

### 2. 登录失败

**解决方案：**
- 确认用户名和密码是否正确
- 检查 `config.yaml` 中的认证配置
- 如果忘记密码，可以编辑配置文件重置

### 3. 实时日志不更新

**检查项：**
- 浏览器是否支持WebSocket
- 检查浏览器控制台是否有WebSocket错误
- 确认MQTT客户端是否正常接收消息

### 4. 配置保存后不生效

**说明：**
部分配置需要重启应用才能生效，包括：
- MQTT配置
- Web服务端口
- 处理器启用/禁用

### 5. 局域网无法访问

**解决方案：**
- 确认 `web.host` 设置为 `0.0.0.0`
- 检查Windows防火墙设置
- 确认端口18081已开放

## 安全建议

1. ⚠️ **立即修改默认密码**
2. 🔒 如果仅本机使用，将 `web.host` 设置为 `127.0.0.1`
3. 🛡️ 在生产环境中启用认证（`web.auth.enabled: true`）
4. 🔐 使用强密码（至少8位，包含字母、数字、特殊字符）
5. 🚫 不要将Web界面直接暴露到公网

## 更新日志

### v1.0.0 (2024-01)
- ✨ 新增Web管理界面
- ✨ 支持可视化配置管理
- ✨ 实时日志查看功能
- ✨ 统计报表图表展示
- ✨ 钉钉和MQTT测试工具
- ✨ 自动打开浏览器（Windows/Linux）
- ✨ 可选Wails桌面模式

## 技术支持

如有问题或建议，请查看项目文档或提交Issue。

## 许可证

请参考项目根目录的LICENSE文件。

