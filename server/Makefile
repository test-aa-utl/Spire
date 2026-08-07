# ── Server Makefile ──

BINARY_NAME=server
BUILD_DIR=build

# Windows 下加 .exe 后缀
ifeq ($(OS),Windows_NT)
	BINARY=$(BUILD_DIR)/$(BINARY_NAME).exe
else
	BINARY=$(BUILD_DIR)/$(BINARY_NAME)
endif

.PHONY: build run clean test swagger

## build: 编译到 build/ 目录
build:
	@mkdir -p $(BUILD_DIR)
	go build -o $(BINARY) ./cmd/server/main.go
	@echo "→ $(BINARY)"

## run: 编译并运行
run: build
	./server/$(BINARY)

## clean: 清理构建产物
clean:
	rm -rf $(BUILD_DIR)

## test: 运行测试
test:
	go test ./...

## swagger: 生成 Swagger 文档
swagger:
	swag init -g cmd/server/main.go -o docs
