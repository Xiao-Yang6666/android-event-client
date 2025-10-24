# 通知处理器实现总结

## 概述
成功创建了一个新的消息通知处理器，能够根据运行环境（Windows/Linux）自动选择不同的通知方式。

## 实现内容

### 1. 新增文件
- **`internal/handlers/notification.go`** - 通知处理器实现
  - 处理所有类型的消息（验证码、通知、推广等）
  - Windows环境：使用 `go-toast` 库发送系统Toast通知
  - Linux环境：使用钉钉API推送通知
  - 异步执行，优先级为20（在剪贴板处理器之后，钉钉处理器之前）

### 2. 修改文件

#### `configs/config.go`
- 在 `HandlersConfig` 结构体中添加了 `Notification NotificationConfig` 字段
- 新增 `NotificationConfig` 结构体，包含以下配置项：
  - `Enabled` - 是否启用通知
  - `ShowInWindows` - Windows环境是否显示系统通知
  - `UseDingTalkInLinux` - Linux环境是否使用钉钉推送
  - `MaxContentLength` - 通知内容最大长度
- 在 `LoadConfig` 函数中添加了默认配置

#### `configs/config.yaml` 及各构建目录下的配置文件
- 添加了 `notification` 配置项，默认启用所有通知功能
- 配置路径：
  - `configs/config.yaml`
  - `build/configs/config.yaml`
  - `build/release/configs/config.yaml`
  - `build/windows/configs/config.yaml`
  - `dist/sms/configs/config.yaml`

#### `internal/app/handler_manager.go`
- 在 `RegisterAllHandlers` 方法中添加了通知处理器的注册调用
- 新增 `registerNotificationHandler` 方法，负责创建和注册通知处理器
- 根据操作系统输出不同的日志信息

### 3. 依赖项
- 添加了 `github.com/go-toast/toast` 库用于Windows系统通知
- 使用项目已有的 `utils.DingTalkClient` 用于Linux环境的钉钉推送

## 功能特性

### Windows环境
- 接收到消息时弹出系统Toast通知
- 通知标题显示消息类型和发件人
- 通知内容显示消息摘要（可配置最大长度）
- 验证码消息会在通知中突出显示验证码

### Linux环境
- 验证码消息：使用专门的Markdown格式推送到钉钉
- 其他类型消息：使用文本格式推送到钉钉
- 自动包含消息类型、发件人和内容信息

## 配置示例

```yaml
handlers:
  notification:
    enabled: true                    # 启用通知处理器
    show_in_windows: true            # Windows环境显示系统通知
    use_dingtalk_in_linux: true      # Linux环境使用钉钉推送
    max_content_length: 100          # 通知内容最大长度
```

## 处理器优先级

当前处理器优先级顺序（数字越小优先级越高）：
1. ClipboardHandler (优先级10) - 验证码复制到剪贴板
2. **NotificationHandler (优先级20)** - 系统通知/钉钉推送
3. DingTalkHandler (优先级30) - 钉钉验证码推送
4. LoggerHandler - 日志记录
5. StatisticsHandler - 统计信息

## 编译和运行

项目已成功编译，生成的可执行文件位于：
- `build/bin/android-sms-client.exe`

运行程序时，会根据配置自动加载通知处理器。在Windows环境下，程序启动时会输出：
```
已启用Windows系统通知功能
```

在Linux环境下（如果钉钉也启用），会输出：
```
已启用Linux环境下的钉钉通知功能
```

## 注意事项

1. Windows系统通知需要系统支持Toast通知（Windows 10及以上版本）
2. Linux环境下的钉钉推送需要正确配置钉钉机器人的AccessToken和Secret
3. 通知处理器会处理所有类型的消息，如果只想接收特定类型的通知，可以修改 `notification.go` 中的 `WithHandleAllTypes` 设置
4. 可以通过配置文件中的 `enabled` 字段随时启用或禁用通知功能

## 测试建议

1. 在Windows环境下运行程序，发送测试消息，验证Toast通知是否正常弹出
2. 在Linux环境下运行程序，验证消息是否正确推送到钉钉
3. 测试不同类型的消息（验证码、通知、推广等），确认格式正确
4. 测试长消息内容是否被正确截断

