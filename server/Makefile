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

## build-linux: 交叉编译 Linux 版本
build-linux:
	$(MKDIR)
	GOOS=linux GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/server/main.go
	@echo "→ $(BUILD_DIR)/$(BINARY_NAME) (linux/amd64)"

## build-win: 交叉编译 Windows 版本
build-win:
	$(MKDIR)
	GOOS=windows GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME).exe ./cmd/server/main.go
	@echo "→ $(BUILD_DIR)/$(BINARY_NAME).exe (windows/amd64)"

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
