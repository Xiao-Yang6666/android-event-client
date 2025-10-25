@echo off
echo ========================================
echo 构建Android SMS Client（包含Web界面）
echo ========================================

:: 构建前端
echo.
echo 步骤 1/2: 构建前端...
call scripts\build_frontend.bat
if errorlevel 1 (
    echo 错误: 前端构建失败
    exit /b 1
)

:: 构建后端
echo.
echo 步骤 2/2: 构建后端...
echo.

:: 创建输出目录
if not exist "build\bin" mkdir build\bin

:: 构建Go应用
echo 编译Go应用...
go build -o build\bin\android-sms-client.exe -ldflags="-s -w" ./cmd/server
if errorlevel 1 (
    echo 错误: Go编译失败
    exit /b 1
)

echo.
echo ========================================
echo 构建完成！
echo 可执行文件: build\bin\android-sms-client.exe
echo ========================================
echo.
echo 运行应用: .\build\bin\android-sms-client.exe
echo Web界面: http://localhost:18081
echo 默认账号: admin / admin123
echo ========================================

