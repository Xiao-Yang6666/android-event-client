@echo off
REM Android SMS Client 前端构建脚本

setlocal

echo ========================================
echo 构建前端界面
echo ========================================
echo.

REM 检查 Node.js 是否安装
where node >nul 2>&1
if %ERRORLEVEL% neq 0 (
    echo 错误: 未找到 Node.js！
    echo 请先安装 Node.js: https://nodejs.org/
    exit /b 1
)

REM 检查 npm 是否可用
where npm >nul 2>&1
if %ERRORLEVEL% neq 0 (
    echo 错误: 未找到 npm！
    exit /b 1
)

echo Node.js 版本:
node --version
echo.
echo npm 版本:
npm --version
echo.

REM 切换到前端目录
cd /d "%~dp0..\web\frontend"
if %ERRORLEVEL% neq 0 (
    echo 错误: 无法进入前端目录！
    exit /b 1
)

echo 当前目录: %CD%
echo.

REM 检查 node_modules 是否存在，如果不存在则安装依赖
if not exist "node_modules" (
    echo 首次构建，正在安装依赖...
    echo 这可能需要几分钟时间...
    echo.
    call npm install
    if %ERRORLEVEL% neq 0 (
        echo 错误: 依赖安装失败！
        exit /b 1
    )
    echo.
    echo 依赖安装完成
    echo.
)

REM 构建前端
echo 开始构建前端...
echo.
call npm run build
if %ERRORLEVEL% neq 0 (
    echo.
    echo 错误: 前端构建失败！
    exit /b 1
)

echo.
echo ========================================
echo 前端构建完成！
echo 输出目录: web\dist
echo ========================================
echo.

endlocal
exit /b 0

