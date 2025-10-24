# Android SMS Client Windows 安装程序构建指南

本文档介绍如何构建 Android SMS Client 的 Windows 安装程序。

## 前提条件

- Windows 操作系统
- Go 语言环境 (1.22.4 或更高版本)
- Inno Setup 6.x（免费下载：https://jrsoftware.org/isdl.php）

## 目录结构

构建过程将创建以下目录：

```
android-event-client/
├── build/              # 编译输出目录
│   └── windows/        # Windows 平台编译输出
│       ├── bin/        # 可执行文件
│       └── configs/    # 配置文件
├── scripts/            # 构建脚本目录
│   ├── android-sms-client.iss          # Inno Setup 配置脚本
│   └── build_windows_installer.bat     # 一键构建脚本
└── dist/               # 最终安装程序输出目录
    └── AndroidSMSClient-Setup.exe      # 安装程序
```

## 构建步骤

### 1. 安装 Inno Setup

首先确保已安装 Inno Setup 6：

**方法 A：官方下载**
- 访问 https://jrsoftware.org/isdl.php
- 下载 Inno Setup 6（推荐 Unicode 版本）
- 运行安装程序

**方法 B：使用 Scoop（推荐）**
```batch
scoop bucket add extras
scoop install innosetup
```

### 2. 一键构建

运行以下命令一键完成构建过程：

```batch
cd scripts
build_windows_installer.bat
```

这将执行以下步骤：
1. 检查 Go 环境
2. 清理旧的构建文件
3. 为 Windows 环境编译无窗口版本的 Go 程序
4. 复制配置文件
5. 调用 Inno Setup 编译生成安装程序

构建完成后，安装程序将位于 `dist/AndroidSMSClient-Setup.exe`。

### 3. 测试安装程序

双击运行 `dist/AndroidSMSClient-Setup.exe` 进行测试安装。

## 安装程序特性

### 用户体验
- ✅ 图形化安装向导（中文界面）
- ✅ 用户可自由选择安装路径
- ✅ 可选创建桌面快捷方式
- ✅ 自动创建开始菜单项
- ✅ 完整的卸载功能

### 安装内容
- ✅ 程序文件：`{安装目录}\bin\android-sms-client.exe`
- ✅ 配置文件：`{安装目录}\configs\config.yaml`
- ✅ 自动创建目录：`logs\`, `stats\`, `codes\`
- ✅ 目录权限：自动授予用户写入权限

### 智能特性
- ✅ 自动检测已安装版本并提示卸载
- ✅ 卸载时自动关闭运行中的程序
- ✅ 注册到系统"程序和功能"
- ✅ 支持静默安装模式

### 路径自动定位
程序已内置路径自动定位功能：
- 配置文件自动从 `{安装目录}\configs\config.yaml` 读取
- 日志文件自动写入 `{安装目录}\logs\`
- 统计文件自动写入 `{安装目录}\stats\`
- 无论从何处启动程序，路径都会自动正确定位

## 自定义安装程序

如果您需要自定义安装程序，可以修改以下文件：

### 修改 Inno Setup 脚本

编辑 `scripts/android-sms-client.iss` 文件：

**基本信息**
```pascal
#define MyAppName "Android SMS Client"
#define MyAppVersion "1.0.0"
#define MyAppPublisher "Your Company"
```

**添加图标**
```pascal
; 取消注释并提供图标文件路径
SetupIconFile=..\assets\icon.ico
UninstallDisplayIcon={app}\bin\{#MyAppExeName}
```

**添加许可协议**
```pascal
; 取消注释并提供许可协议文件
LicenseFile=..\LICENSE.txt
```

**修改默认安装路径**
```pascal
DefaultDirName={autopf}\{#MyAppName}  ; 可改为其他路径
```

### 修改版本号

同时需要更新以下位置的版本号：
1. `scripts/android-sms-client.iss` - 第 4 行
2. `internal/app/version.go` - 程序版本定义

## 故障排除

### 1. 未找到 Inno Setup

**错误信息：**
```
错误: 未找到 Inno Setup 6！
```

**解决方法：**
- 确保已安装 Inno Setup 6
- 检查安装路径是否为标准路径：`C:\Program Files (x86)\Inno Setup 6\`
- 如果安装在非标准路径，修改 `build_windows_installer.bat` 中的路径检测代码

### 2. Go 编译错误

**错误信息：**
```
编译失败，请检查 Go 环境和源代码！
```

**解决方法：**
- 确保 Go 环境已正确安装：运行 `go version`
- 确保 Go 版本 ≥ 1.22.4
- 检查是否有足够的磁盘空间
- 确保所有依赖已下载：运行 `go mod tidy`

### 3. 配置文件复制失败

**解决方法：**
- 确保 `configs/config.yaml` 文件存在
- 检查文件权限

### 4. 安装程序运行失败

如果安装程序运行时失败：

- **权限问题**：右键安装程序，选择"以管理员身份运行"
- **旧版本冲突**：先卸载旧版本
- **杀毒软件拦截**：临时关闭杀毒软件或添加信任

### 5. 程序无法启动

如果安装后程序无法启动：

- 检查 `{安装目录}\configs\config.yaml` 是否存在
- 查看 `{安装目录}\logs\` 目录下的日志文件
- 确保 MQTT 配置正确

## 高级功能

### 静默安装

支持命令行静默安装：

```batch
AndroidSMSClient-Setup.exe /VERYSILENT /SUPPRESSMSGBOXES /DIR="C:\MyApp"
```

参数说明：
- `/VERYSILENT` - 完全静默安装
- `/SUPPRESSMSGBOXES` - 抑制消息框
- `/DIR="路径"` - 指定安装目录
- `/TASKS="desktopicon"` - 创建桌面快捷方式

### 企业部署

适合企业批量部署：

```batch
REM 批量安装脚本
for %%i in (PC1 PC2 PC3) do (
    psexec \\%%i -c AndroidSMSClient-Setup.exe /VERYSILENT /DIR="C:\AndroidSMS"
)
```

## 更多信息

- **Inno Setup 文档**：https://jrsoftware.org/ishelp/
- **Go 语言文档**：https://golang.org/doc/
- **项目仓库**：https://github.com/yourusername/android-event-client
