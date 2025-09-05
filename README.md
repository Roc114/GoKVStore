# GoKVStore - 现代化键值存储系统

一个基于 Go + Next.js 的现代化键值存储系统，采用内存存储、ConnectRPC 和并发安全设计。

## 🚀 技术栈

### 后端
- **语言**: Go 1.21+
- **框架**: 原生 HTTP 服务器 + ConnectRPC
- **存储**: 内存存储（线程安全，支持并发）
- **协议**: HTTP/2 + ConnectRPC + RESTful API（向后兼容）
- **并发**: 连接池管理、读写锁、原子操作

### 前端
- **框架**: Next.js 14
- **语言**: TypeScript
- **样式**: Tailwind CSS
- **状态管理**: React Hooks
- **RPC 客户端**: ConnectRPC 客户端

## 📁 项目结构

```
GoKVStore/
├── backend/                    # Go 后端服务
│   ├── cmd/
│   │   └── server/
│   │       └── main.go        # 服务器入口
│   ├── internal/
│   │   ├── service/
│   │   │   ├── kvstore.go     # 业务逻辑实现
│   │   │   ├── kvstore_connect.go # ConnectRPC 处理器
│   │   │   ├── connection_pool.go # 连接池管理
│   │   │   └── *_test.go      # 单元测试
│   │   └── store/
│   │       ├── memory.go      # 内存存储实现
│   │       └── *_test.go      # 存储层测试
│   ├── go.mod                 # Go 模块文件
│   └── buf.gen.yaml           # Buf 代码生成配置
├── frontend/                   # Next.js 前端应用
│   ├── src/
│   │   ├── app/               # Next.js App Router
│   │   ├── components/        # React 组件
│   │   │   ├── SetOperation.tsx    # 设置操作组件
│   │   │   ├── GetOperation.tsx    # 获取操作组件
│   │   │   └── ServiceStats.tsx    # 服务统计组件
│   │   └── lib/               # 工具库
│   │       ├── client.ts      # 传统 HTTP 客户端
│   │       └── rpc-client.ts  # ConnectRPC 客户端
│   ├── package.json           # 前端依赖
│   ├── next.config.js         # Next.js 配置
│   ├── tailwind.config.js     # Tailwind 配置
│   └── tsconfig.json          # TypeScript 配置
├── proto/                      # Protocol Buffers 定义
│   └── kvstore/
│       └── v1/
│           └── kvstore.proto  # 服务接口定义
├── buf.yaml                    # Buf 工作区配置
├── Makefile                    # 构建脚本
├── README.md                   # 项目说明
├── RPC_GUIDE.md               # ConnectRPC 使用指南
└── backend/TESTING.md         # 测试指南
```

## 🛠️ 快速开始

### 前置要求

- **Go**: 1.21 或更高版本
- **Node.js**: 18 或更高版本
- **npm**: 8 或更高版本

### 安装依赖

```bash
# 安装所有依赖
make install-deps
```

### 运行服务

#### 方式一：使用 Makefile（推荐）

```bash
# 同时运行前后端服务
make dev
```

#### 方式二：分别运行

```bash
# 终端 1: 启动后端服务
make run-backend

# 终端 2: 启动前端服务
make run-frontend
```

### 访问应用

- **前端界面**: http://localhost:3456
- **后端 API**: http://localhost:8765
- **ConnectRPC 端点**: http://localhost:8765/kvstore.v1.KVStoreService/
- **健康检查**: http://localhost:8765/health
- **统计信息**: http://localhost:8765/stats

## 📖 使用说明

### 键值存储操作

1. **设置键值对 (Set)**
   - 在左侧 "Set Operation" 区域输入键和值
   - 点击 "Set" 按钮存储数据

2. **获取键值 (Get)**
   - 在中间 "Get Operation" 区域输入要查询的键
   - 点击 "Get" 按钮获取对应的值

3. **服务状态监控**
   - 在右侧 "Service Status" 区域查看实时统计信息
   - 包括连接池状态、存储统计、请求计数等

### API 接口

#### ConnectRPC 端点（推荐）

**Set 操作**:
```bash
curl -X POST http://localhost:8765/kvstore.v1.KVStoreService/Set \
  -H "Content-Type: application/json" \
  -H "Connect-Protocol-Version: 1" \
  -d '{"key": "mykey", "value": "myvalue"}'
```

**Get 操作**:
```bash
curl -X POST http://localhost:8765/kvstore.v1.KVStoreService/Get \
  -H "Content-Type: application/json" \
  -H "Connect-Protocol-Version: 1" \
  -d '{"key": "mykey"}'
```

**响应格式**:
```json
{
  "success": true,
  "message": "Key-value pair set successfully"
}
```

#### 传统 HTTP 端点（向后兼容）

**Set 操作**:
```bash
curl -X POST http://localhost:8765/set \
  -d "key=mykey&value=myvalue"
```

**Get 操作**:
```bash
curl -X POST http://localhost:8765/get \
  -d "key=mykey"
```

#### 监控端点

**健康检查**:
```bash
curl http://localhost:8765/health
```

**统计信息**:
```bash
curl http://localhost:8765/stats
```

## 🔌 ConnectRPC 特性

### 现代化 RPC 通信
- **类型安全**: 基于 Protocol Buffers 的强类型定义
- **HTTP/2 支持**: 更好的性能和并发处理
- **双向兼容**: 支持 gRPC 和 REST 两种模式
- **Web 友好**: 前端可以直接调用，无需代理

### 并发安全设计
- **连接池管理**: 控制最大并发连接数（默认 1000）
- **读写锁**: 保护共享资源的并发访问
- **原子操作**: 使用 `sync/atomic` 进行计数操作
- **超时控制**: 防止长时间阻塞（默认 30 秒）

### 实时监控
- **服务统计**: 请求计数、响应时间、错误率
- **连接池状态**: 活跃连接、总连接、拒绝连接
- **存储统计**: 键值对数量、读写操作计数
- **健康检查**: 服务状态实时监控

### 错误处理
- **参数验证**: 自动验证请求参数
- **错误码**: 标准化的错误响应
- **优雅降级**: 服务过载时的保护机制
- **详细日志**: 便于调试和监控

## 🔧 开发指南

### 构建项目

```bash
# 构建后端
make build-backend

# 构建前端
make build-frontend
```

### 代码生成

项目使用 Protocol Buffers 定义服务接口，如需修改接口：

1. 编辑 `proto/kvstore/v1/kvstore.proto`
2. 运行代码生成（需要安装 buf 工具）

### 项目配置

#### 环境变量

前端支持以下环境变量：

- `NEXT_PUBLIC_API_URL`: 后端 API 地址（默认: http://localhost:8765）

#### 端口配置

- 后端默认端口: 8765
- 前端默认端口: 3456

## 🧪 测试

### 后端测试

```bash
# 运行所有测试
make test

# 运行测试并生成覆盖率报告
make test-coverage

# 或者直接使用 go 命令
cd backend
go test ./... -v
go test ./... -cover
```

### 前端测试

```bash
cd frontend
npm test
```

### 测试覆盖率

- **Service 层**: 92.3% 覆盖率
- **Store 层**: 100% 覆盖率
- 包含并发测试、边界测试、集成测试

## 🚀 部署

### 生产环境构建

```bash
# 构建生产版本
make build-backend
make build-frontend

# 运行生产版本
cd backend && ./bin/server
cd frontend && npm start
```

### Docker 部署

```bash
# 构建镜像
docker build -t kvstore-backend ./backend
docker build -t kvstore-frontend ./frontend

# 运行容器
docker run -p 8080:8080 kvstore-backend
docker run -p 3000:3000 kvstore-frontend
```

## 🎯 核心特性

### ✅ 已实现
- [x] **ConnectRPC 支持**: 现代化的 RPC 通信
- [x] **并发安全**: 读写锁、原子操作、连接池管理
- [x] **内存存储**: 高性能线程安全的键值存储
- [x] **实时监控**: 服务状态、连接池、统计信息
- [x] **单元测试**: 92.3%+ 测试覆盖率
- [x] **前后端集成**: TypeScript RPC 客户端
- [x] **健康检查**: 服务状态监控
- [x] **向后兼容**: 保持传统 HTTP API

### 🚧 开发计划
- [ ] 数据持久化支持
- [ ] Redis 存储后端
- [ ] 用户认证和授权
- [ ] 键值过期时间 (TTL)
- [ ] 批量操作支持
- [ ] 性能基准测试
- [ ] 分布式部署支持
- [ ] 限流和熔断

## 🤝 贡献指南

1. Fork 项目
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 打开 Pull Request

## 📄 许可证

本项目采用 MIT 许可证 - 查看 [LICENSE](LICENSE) 文件了解详情。

## 🙏 致谢

- [Go](https://golang.org/) - 后端编程语言
- [Next.js](https://nextjs.org/) - React 框架
- [Tailwind CSS](https://tailwindcss.com/) - CSS 框架
- [ConnectRPC](https://connectrpc.com/) - 现代化 RPC 框架
- [Protocol Buffers](https://developers.google.com/protocol-buffers) - 数据序列化
- [Testify](https://github.com/stretchr/testify) - Go 测试框架

## 📞 联系方式

- 项目地址: [https://github.com/Roc114/GoKVStore](https://github.com/Roc114/GoKVStore)
- 问题反馈: [Issues](https://github.com/Roc114/GoKVStore/issues)

## 🚀 快速测试

### 1. 启动服务
```bash
# 启动后端
cd backend && ./bin/server

# 启动前端（新终端）
cd frontend && npm run dev
```

### 2. 测试 ConnectRPC
```bash
# 设置键值对
curl -X POST http://localhost:8765/kvstore.v1.KVStoreService/Set \
  -H "Content-Type: application/json" \
  -H "Connect-Protocol-Version: 1" \
  -d '{"key": "hello", "value": "world"}'

# 获取值
curl -X POST http://localhost:8765/kvstore.v1.KVStoreService/Get \
  -H "Content-Type: application/json" \
  -H "Connect-Protocol-Version: 1" \
  -d '{"key": "hello"}'
```

### 3. 查看统计信息
```bash
curl http://localhost:8765/stats | python3 -m json.tool
```

### 4. 访问前端界面
打开浏览器访问: http://localhost:3456

---

⭐ 如果这个项目对你有帮助，请给它一个星标！
