.PHONY: build clean run test

# 版本信息
VERSION_MAJOR := 1
VERSION_MINOR := 0
VERSION_PATCH := 0
COMMIT_HASH := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_DATE := $(shell date +"%Y-%m-%d")
VERSION := $(VERSION_MAJOR).$(VERSION_MINOR).$(VERSION_PATCH)

# 构建参数
LDFLAGS := -X 'android-event-client/internal/app.BuildVersion=$(VERSION)' \
           -X 'android-event-client/internal/app.CommitHash=$(COMMIT_HASH)' \
           -X 'android-event-client/internal/app.BuildDate=$(BUILD_DATE)'

# 目标平台
GOOS ?= $(shell go env GOOS)
GOARCH ?= $(shell go env GOARCH)

# 输出文件名
OUTPUT := android-sms-client
ifeq ($(GOOS),windows)
	OUTPUT := $(OUTPUT).exe
endif

# 默认目标
all: build

# 构建应用程序
build:
	@echo "构建版本: $(VERSION)"
	@echo "提交哈希: $(COMMIT_HASH)"
	@echo "构建日期: $(BUILD_DATE)"
	@echo "目标平台: $(GOOS)/$(GOARCH)"
	@echo "正在构建应用程序..."
	@GOOS=$(GOOS) GOARCH=$(GOARCH) go build -ldflags "$(LDFLAGS)" -o $(OUTPUT) ./cmd/server
	@echo "构建成功: $(OUTPUT)"

# 清理构建产物
clean:
	@echo "清理构建产物..."
	@rm -f $(OUTPUT)
	@echo "清理完成"

# 运行应用程序
run: build
	@echo "运行应用程序..."
	@./$(OUTPUT)

# 运行测试
test:
	@echo "运行测试..."
	@go test -v ./...

# 交叉编译 Windows 版本
windows:
	@make build GOOS=windows GOARCH=amd64

# 交叉编译 Linux 版本
linux:
	@make build GOOS=linux GOARCH=amd64
