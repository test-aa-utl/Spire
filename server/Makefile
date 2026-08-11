# ── Server Makefile ──

BINARY_NAME=server
BUILD_DIR=build

ifeq ($(OS),Windows_NT)
	MKDIR=if not exist $(BUILD_DIR) mkdir $(BUILD_DIR)
	RM=cmd /c "if exist $(BUILD_DIR) rmdir /s /q $(BUILD_DIR)"
else
	MKDIR=mkdir -p $(BUILD_DIR)
	RM=rm -rf $(BUILD_DIR)
endif

.PHONY: build build-linux build-win run clean test swagger

## build: 编译（当前平台）
build:
	$(MKDIR)
	go build -o $(BUILD_DIR)/$(BINARY_NAME)$(if $(findstring Windows_NT,$(OS)),.exe,) ./cmd/server/main.go
	@echo "→ $(BUILD_DIR)/$(BINARY_NAME)$(if $(findstring Windows_NT,$(OS)),.exe,)"

## run: 编译并运行
run: build
	./$(BUILD_DIR)/$(BINARY_NAME)$(if $(findstring Windows_NT,$(OS)),.exe,)

## clean: 清理构建产物
clean:
	$(RM)

## test: 运行测试
test:
	go test ./...

## swagger: 生成 Swagger 文档
swagger:
	swag init -g cmd/server/main.go -o docs
