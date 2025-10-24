# Android SMS Client - Windows 安装程序构建完成总结

## ✅ 已完成的修改

### 1. 程序代码修改

#### ✅ main.go
- 添加了可执行文件路径检测
- 实现配置文件相对路径到绝对路径的自动转换
- 位置：第 38-51 行

#### ✅ configs/config.go
- 新增 `ResolveRelativePaths()` 方法
- 自动将日志和统计目录的相对路径转换为基于安装根目录的绝对路径
- 位置：第 189-199 行

#### ✅ internal/app/app.go
- 在 `NewApp()` 函数中添加安装根目录检测
- 调用 `ResolveRelativePaths()` 解析路径
- 添加详细的路径日志输出
- 位置：第 25-45 行

### 2. 构建脚本创建

#### ✅ scripts/android-sms-client.iss
Inno Setup 安装脚本，功能包括：
- 中文安装界面
- 用户可选择安装路径
- 自动创建开始菜单和桌面快捷方式
- 自动创建必要的目录（logs、stats、codes）
- 设置目录权限
- 检测并提示卸载旧版本
- 卸载时自动关闭运行中的程序

#### ✅ scripts/build_windows_installer.bat
一键构建脚本，功能包括：
- 自动检查 Go 和 Inno Setup 环境
- 清理旧构建文件
- 编译无窗口版本的 Windows 程序
- 自动调用 Inno Setup 生成安装程序
- 详细的进度提示和错误处理

### 3. 文档更新

#### ✅ WINDOWS_INSTALLER_README.md
完全重写，包含：
- Inno Setup 安装指南
- 详细的构建步骤
- 安装程序特性说明
- 自定义配置方法
- 完整的故障排除指南
- 高级功能（静默安装、企业部署）

#### ✅ scripts/README.md
新建快速开始指南，包含：
- 快速开始步骤
- 文件说明
- 构建流程图
- 常见自定义配置
- 测试方法

### 4. 清理工作

#### ✅ 删除旧文件
- 删除 `build_windows_silent.bat`（被新脚本替代）

## 🎯 核心功能特性

### 路径自动定位
程序现在能够：
1. 自动检测可执行文件位置
2. 基于 exe 所在目录（bin/）定位安装根目录
3. 自动转换配置文件路径：`{安装根}/configs/config.yaml`
4. 自动转换日志目录：`{安装根}/logs/`
5. 自动转换统计目录：`{安装根}/stats/`

**无论从何处启动程序（桌面快捷方式、开始菜单、直接双击），路径都能正确定位！**

### 安装程序特性
- ✅ 图形化安装向导（中文界面）
- ✅ 用户可自由选择安装路径
- ✅ 可选创建桌面快捷方式
- ✅ 自动创建开始菜单项
- ✅ 完整的卸载功能
- ✅ 自动检测旧版本
- ✅ 注册到"程序和功能"
- ✅ 支持静默安装

## 📦 使用方法

### 构建安装程序

```batch
cd scripts
build_windows_installer.bat
```

### 输出文件

```
dist/AndroidSMSClient-Setup.exe
```

### 安装后目录结构

```
C:\Program Files\Android SMS Client\  (用户可选)
├── bin\
│   └── android-sms-client.exe
├── configs\
│   └── config.yaml
├── logs\           (程序运行时自动创建)
├── stats\          (程序运行时自动创建)
└── codes\          (程序运行时自动创建)
```

## 🔧 技术细节

### 路径解析逻辑

```
1. 程序启动
   ↓
2. 获取 exe 路径: C:\Program Files\Android SMS Client\bin\android-sms-client.exe
   ↓
3. 提取 exe 目录: C:\Program Files\Android SMS Client\bin
   ↓
4. 计算安装根目录: C:\Program Files\Android SMS Client
   ↓
5. 转换配置文件路径:
   - 输入: configs/config.yaml (相对路径)
   - 输出: C:\Program Files\Android SMS Client\configs\config.yaml
   ↓
6. 加载配置
   ↓
7. 解析配置中的相对路径:
   - logs → C:\Program Files\Android SMS Client\logs
   - stats → C:\Program Files\Android SMS Client\stats
```

### 工作目录无关性

程序不再依赖工作目录（Current Working Directory），即使从其他位置启动也能正常工作：

```batch
# 这些都能正常工作
cd C:\
"C:\Program Files\Android SMS Client\bin\android-sms-client.exe"

cd D:\
"C:\Program Files\Android SMS Client\bin\android-sms-client.exe"

# 通过快捷方式启动也正常
```

## 📝 测试建议

### 1. 编译测试
```batch
cd scripts
build_windows_installer.bat
```
检查是否成功生成 `dist/AndroidSMSClient-Setup.exe`

### 2. 安装测试
- 运行安装程序
- 选择非默认安装路径（如 `D:\MyApps\AndroidSMS`）
- 完成安装

### 3. 功能测试
- 通过桌面快捷方式启动
- 通过开始菜单启动
- 检查日志文件是否正确写入安装目录的 logs 文件夹
- 检查统计文件是否正确写入安装目录的 stats 文件夹

### 4. 配置测试
- 修改 `{安装目录}\configs\config.yaml`
- 重启程序
- 验证新配置是否生效

### 5. 卸载测试
- 从"程序和功能"卸载
- 或从开始菜单选择"卸载"
- 验证程序是否完全卸载

## 🎉 优势总结

1. **用户友好**：标准的 Windows 安装体验
2. **灵活部署**：用户可选择任意安装路径
3. **自动定位**：程序自动适应安装位置
4. **易于维护**：统一的构建和打包流程
5. **专业规范**：符合 Windows 应用标准
6. **企业就绪**：支持静默安装和批量部署

## 🔗 相关文档

- 详细构建指南：[WINDOWS_INSTALLER_README.md](WINDOWS_INSTALLER_README.md)
- 快速开始：[scripts/README.md](scripts/README.md)
- Inno Setup 官方文档：https://jrsoftware.org/ishelp/

## 📌 注意事项

1. 首次构建需要安装 Inno Setup 6
2. 确保 Go 版本 ≥ 1.22.4
3. 编译后的 exe 是无窗口版本（后台运行）
4. 安装需要管理员权限
5. 卸载会自动关闭运行中的程序

---

**构建完成时间**：2025-10-24
**版本**：1.0.0

