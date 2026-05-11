.PHONY: all build run fmt vet gotool clean tidy test help rename

APP_NAME := web_template
BIN_DIR := bin
BINARY := $(BIN_DIR)/$(APP_NAME)
MAIN := ./cmd/server

# 默认执行，格式化、检查代码并编译
all: gotool build

# 编译项目
build:
	@mkdir -p $(BIN_DIR)
	go build -o $(BINARY) $(MAIN)

# 运行项目
run:
	go run $(MAIN)

# 格式化 Go 代码
fmt:
	go fmt ./...

# 运行 go vet 进行静态代码检查
vet:
	go vet ./...

# 组合命令：格式化并检查
gotool: fmt vet

# 整理 go.mod/go.sum 文件，下载缺失的依赖，移除未使用的依赖
tidy:
	go mod tidy

# 运行所有的测试用例
test:
	go test ./...

# 清理构建产物和临时文件
clean:
	@rm -rf $(BIN_DIR)
	@rm -rf tmp

# 一键重命名项目脚本，将自动修改所有 .go、go.mod、Makefile 和 yaml 中的旧模块名
rename:
	@if [ -z "$(NEW_NAME)" ]; then \
		echo "Usage: make rename NEW_NAME=your_new_project_name"; \
		exit 1; \
	fi
	@OLD_MODULE=$$(go list -m); \
	echo "Renaming module from $$OLD_MODULE to $(NEW_NAME)..."; \
	find . -type f \( -name "*.go" -o -name "go.mod" -o -name "Makefile" -o -name "*.yaml" -o -name "*.yml" \) \
		-not -path "./.git/*" \
		-exec perl -pi -e "s|\Q$$OLD_MODULE\E|$(NEW_NAME)|g" {} +; \
	perl -pi -e "s|APP_NAME := .*|APP_NAME := $(notdir $(NEW_NAME))|g" Makefile; \
	go mod tidy; \
	echo "Project renamed to $(NEW_NAME) successfully!"

help:
	@echo "make                  - 格式化、检查并编译项目"
	@echo "make build            - 编译项目，输出到 bin/目录"
	@echo "make run              - 运行项目"
	@echo "make fmt              - 格式化 Go 代码"
	@echo "make vet              - 运行 go vet 检查"
	@echo "make gotool           - 执行 fmt 和 vet"
	@echo "make tidy             - 整理 go.mod/go.sum"
	@echo "make test             - 运行测试"
	@echo "make clean            - 清理构建产物"
	@echo "make rename NEW_NAME=xxx - 修改 Go module 名称"