.PHONY: help build-backend build-frontend run-backend run-frontend dev clean install-deps test test-coverage

# 默认目标
help:
	@echo "可用的命令:"
	@echo "  install-deps  - 安装所有依赖"
	@echo "  build-backend - 构建后端"
	@echo "  build-frontend- 构建前端"
	@echo "  run-backend  - 运行后端服务"
	@echo "  run-frontend - 运行前端服务"
	@echo "  dev          - 同时运行前后端服务"
	@echo "  test         - 运行后端测试"
	@echo "  test-coverage- 运行测试并生成覆盖率报告"
	@echo "  clean        - 清理构建文件"

# 安装依赖
install-deps:
	@echo "安装后端依赖..."
	cd backend && go mod tidy
	@echo "安装前端依赖..."
	cd frontend && npm install

# 构建后端
build-backend:
	@echo "构建后端..."
	cd backend && go build -o bin/server cmd/server/main.go

# 构建前端
build-frontend:
	@echo "构建前端..."
	cd frontend && npm run build

# 运行后端
run-backend:
	@echo "启动后端服务..."
	cd backend && go run cmd/server/main.go

# 运行前端
run-frontend:
	@echo "启动前端服务..."
	cd frontend && npm run dev

# 开发模式（同时运行前后端）
dev:
	@echo "启动开发模式..."
	@make -j2 run-backend run-frontend

# 运行测试
test:
	@echo "运行后端测试..."
	cd backend && go test ./... -v

# 运行测试并生成覆盖率报告
test-coverage:
	@echo "运行测试并生成覆盖率报告..."
	cd backend && go test ./... -coverprofile=coverage.out
	cd backend && go tool cover -html=coverage.out -o coverage.html
	@echo "覆盖率报告已生成: backend/coverage.html"

# 清理构建文件
clean:
	@echo "清理构建文件..."
	rm -rf backend/bin
	rm -rf frontend/.next
	rm -rf frontend/node_modules
	rm -rf backend/go.sum
