; Android SMS Client Inno Setup 安装脚本
; 版本: 1.0.0

#define MyAppName "Android SMS Client"
#define MyAppVersion "1.0.0"
#define MyAppPublisher "Your Company"
#define MyAppURL "https://github.com/yourusername/android-event-client"
#define MyAppExeName "android-sms-client.exe"

[Setup]
; 应用程序基本信息
AppId={{8A9B5C6D-1E2F-4A3B-9C8D-7E6F5A4B3C2D}
AppName={#MyAppName}
AppVersion={#MyAppVersion}
AppVerName={#MyAppName} {#MyAppVersion}
AppPublisher={#MyAppPublisher}
AppPublisherURL={#MyAppURL}
AppSupportURL={#MyAppURL}
AppUpdatesURL={#MyAppURL}

; 默认安装路径
DefaultDirName={autopf}\{#MyAppName}
DefaultGroupName={#MyAppName}

; 允许用户修改安装路径
DisableProgramGroupPage=no
DisableDirPage=no

; 输出设置
OutputDir=..\dist
OutputBaseFilename=AndroidSMSClient-Setup
Compression=lzma
SolidCompression=yes

; 安装时需要管理员权限
PrivilegesRequired=admin

; Windows 版本要求（Windows 7 及以上）
MinVersion=6.1

; 安装/卸载图标（可选，需要提供图标文件）
; SetupIconFile=..\assets\icon.ico
; UninstallDisplayIcon={app}\bin\{#MyAppExeName}

; 许可协议（可选）
; LicenseFile=..\LICENSE.txt

; 安装向导样式
WizardStyle=modern

[Languages]
; Name: "english"; MessagesFile: "compiler:Default.isl"
; 如果已安装中文语言包，可以取消下面的注释并注释掉上面的英文
Name: "chinesesimplified"; MessagesFile: "compiler:Languages\ChineseSimplified.isl"

[Tasks]
Name: "desktopicon"; Description: "创建桌面快捷方式(&D)"; GroupDescription: "其他快捷方式:"; Flags: unchecked

[Files]
; 可执行文件
Source: "..\build\windows\bin\{#MyAppExeName}"; DestDir: "{app}\bin"; Flags: ignoreversion

; 配置文件
Source: "..\build\windows\configs\config.yaml"; DestDir: "{app}\configs"; Flags: ignoreversion

; 说明文件（如果存在）
; Source: "..\README.md"; DestDir: "{app}"; Flags: ignoreversion isreadme
; Source: "..\LICENSE.txt"; DestDir: "{app}"; Flags: ignoreversion

[Dirs]
; 创建必要的目录
Name: "{app}\logs"; Permissions: users-modify
Name: "{app}\stats"; Permissions: users-modify
Name: "{app}\codes"; Permissions: users-modify

[Icons]
; 开始菜单快捷方式
Name: "{group}\{#MyAppName}"; Filename: "{app}\bin\{#MyAppExeName}"; WorkingDir: "{app}"; Comment: "启动 {#MyAppName}"
Name: "{group}\配置文件"; Filename: "{app}\configs\config.yaml"; Comment: "编辑配置文件"
Name: "{group}\卸载 {#MyAppName}"; Filename: "{uninstallexe}"; Comment: "卸载 {#MyAppName}"

; 桌面快捷方式（如果用户选择）
Name: "{autodesktop}\{#MyAppName}"; Filename: "{app}\bin\{#MyAppExeName}"; WorkingDir: "{app}"; Tasks: desktopicon; Comment: "启动 {#MyAppName}"

[Run]
; 安装完成后提供选项启动程序
Filename: "{app}\bin\{#MyAppExeName}"; Description: "立即启动 {#MyAppName}"; Flags: nowait postinstall skipifsilent; WorkingDir: "{app}"

[Code]
// 检查是否已安装旧版本
function InitializeSetup(): Boolean;
var
  OldVersion: String;
  Uninstaller: String;
  ErrorCode: Integer;
begin
  // 检查注册表中是否有旧版本
  if RegQueryStringValue(HKLM, 'Software\Microsoft\Windows\CurrentVersion\Uninstall\{8A9B5C6D-1E2F-4A3B-9C8D-7E6F5A4B3C2D}_is1', 'UninstallString', Uninstaller) then
  begin
    if MsgBox('检测到已安装的旧版本，是否先卸载？', mbConfirmation, MB_YESNO) = IDYES then
    begin
      Exec(RemoveQuotes(Uninstaller), '/SILENT', '', SW_HIDE, ewWaitUntilTerminated, ErrorCode);
    end;
  end;
  Result := True;
end;

// 卸载前停止运行中的程序
function InitializeUninstall(): Boolean;
var
  ResultCode: Integer;
begin
  // 尝试关闭正在运行的程序
  Exec('taskkill', '/F /IM {#MyAppExeName}', '', SW_HIDE, ewWaitUntilTerminated, ResultCode);
  Result := True;
end;

