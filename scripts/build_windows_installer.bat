@echo off
REM Android SMS Client Windows 安装程序构建脚本
REM 使用 Inno Setup 创建专业的 Windows 安装程序

setlocal enabledelayedexpansion

echo ===================================================
echo Android SMS Client Windows 安装程序构建工具
echo ===================================================
echo.
echo 目标安装结构:
echo - 应用程序: 安装目录根路径
echo - 配置文件: configs 子目录
echo - 数据文件: data 子目录
echo.

REM 检查是否在正确的目录
if not exist "%~dp0android-sms-client.iss" (
    echo 错误: 请在 scripts 目录下运行此脚本！
    pause
    exit /b 1
)

REM 切换到项目根目录
cd /d "%~dp0.."
set PROJECT_ROOT=%CD%

echo [1/7] 检查 Go 环境...
go version >nul 2>&1
if %ERRORLEVEL% neq 0 (
    echo 错误: 未找到 Go 环境，请先安装 Go！
    pause
    exit /b 1
)
echo Go 环境检查通过

echo.
echo [2/7] 清理旧的构建文件...
if exist "build\windows" rmdir /s /q "build\windows"
if exist "dist\AndroidSMSClient-Setup.exe" del /f /q "dist\AndroidSMSClient-Setup.exe"

echo.
echo [3/7] 创建构建目录结构...
mkdir "build\windows" 2>nul
mkdir "build\windows\configs" 2>nul
mkdir "build\windows\data" 2>nul
mkdir "dist" 2>nul

echo.
echo [4/7] 构建前端界面...
call scripts\build_frontend.bat
if %ERRORLEVEL% neq 0 (
    echo 错误: 前端构建失败！
    pause
    exit /b 1
)
echo 前端构建完成

echo.
echo [5/7] 编译 Windows 版本（包含Web界面）...
set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0

REM 使用 -H=windowsgui 隐藏控制台窗口，程序将作为后台服务运行，通过系统托盘访问
go build -o "build\windows\android-sms-client.exe" -ldflags="-s -w -H=windowsgui" .
if %ERRORLEVEL% neq 0 (
    echo 编译失败，请检查 Go 环境和源代码！
    pause
    exit /b 1
)
echo 编译成功: build\windows\android-sms-client.exe

echo.
echo [6/7] 复制配置文件...
copy "data\config.yaml" "build\windows\configs\" >nul
if %ERRORLEVEL% neq 0 (
    echo 错误: 复制配置文件失败！
    pause
    exit /b 1
)
echo 配置文件复制完成

echo.
echo [7/7] 复制前端文件到构建目录...
if not exist "build\windows\web\dist" mkdir "build\windows\web\dist"
xcopy /E /I /Y "web\dist\*" "build\windows\web\dist\" >nul
if %ERRORLEVEL% neq 0 (
    echo 错误: 复制前端文件失败！
    pause
    exit /b 1
)
echo 前端文件复制完成

echo.
echo [8/7] 准备数据目录...
REM 如果需要在安装包中包含示例数据，可以在这里复制
REM copy "data\*.yaml" "build\windows\data\" >nul 2>&1
echo 数据目录准备完成（运行时将创建数据库文件）

echo.
echo [9/7] 构建安装程序...

REM 检查 Inno Setup 是否安装
set ISCC_PATH=
if exist "C:\Program Files (x86)\Inno Setup 6\ISCC.exe" (
    set "ISCC_PATH=C:\Program Files (x86)\Inno Setup 6\ISCC.exe"
) else if exist "C:\Program Files\Inno Setup 6\ISCC.exe" (
    set "ISCC_PATH=C:\Program Files\Inno Setup 6\ISCC.exe"
) else if exist "%ProgramFiles(x86)%\Inno Setup 6\ISCC.exe" (
    set "ISCC_PATH=%ProgramFiles(x86)%\Inno Setup 6\ISCC.exe"
) else if exist "%ProgramFiles%\Inno Setup 6\ISCC.exe" (
    set "ISCC_PATH=%ProgramFiles%\Inno Setup 6\ISCC.exe"
)

if not defined ISCC_PATH (
    echo.
    echo ===============================================
    echo 错误: 未找到 Inno Setup 6！
    echo.
    echo 请从以下地址下载并安装 Inno Setup 6:
    echo https://jrsoftware.org/isdl.php
    echo.
    echo 或者使用 Scoop 安装:
    echo scoop bucket add extras
    echo scoop install innosetup
    echo ===============================================
    pause
    exit /b 1
)

echo 找到 Inno Setup: !ISCC_PATH!
echo 开始编译安装程序...
echo.

"!ISCC_PATH!" "%PROJECT_ROOT%\scripts\android-sms-client.iss"

if %ERRORLEVEL% neq 0 (
    echo.
    echo 错误: 安装程序构建失败！
    pause
    exit /b 1
)

echo.
echo ===================================================
echo 构建完成！
echo.
echo 安装程序位置: %PROJECT_ROOT%\dist\AndroidSMSClient-Setup.exe
echo.
echo 此安装程序包含完整的 Web 管理界面。
echo 安装后访问: http://localhost:18081
echo 默认账号: admin / admin123
echo.
echo 可以将此安装程序分发给用户安装使用。
echo ===================================================
echo.

REM 询问是否打开输出目录
set /p OPEN_FOLDER="是否打开输出目录? (Y/N): "
if /i "%OPEN_FOLDER%"=="Y" (
    explorer "%PROJECT_ROOT%\dist"
)

endlocal

