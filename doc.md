# Go + ConnectRPC + Next.js 键值存储系统开发指南

## 项目概述

本项目实现一个基于内存的键值存储系统，采用现代化的技术栈：
- **后端**：Go + ConnectRPC
- **前端**：Next.js + TypeScript
- **通信协议**：Protocol Buffers + HTTP/2

## 项目结构

```
kvstore-project/
├── backend/                    # Go 后端服务
│   ├── cmd/
│   │   └── server/
│   │       └── main.go        # 服务器入口
│   ├── internal/
│   │   ├── service/
│   │   │   └── kvstore.go     # 业务逻辑实现
│   │   └── store/
│   │       └── memory.go      # 内存存储实现
│   ├── proto/
│   │   ├── kvstore/
│   │   │   └── v1/
│   │   │       ├── kvstore.proto      # Protocol Buffers 定义
│   │   │       ├── kvstore.pb.go      # 生成的 Go 代码
│   │   │       └── kvstoreconnect/    # 生成的 Connect 代码
│   │   │           └── kvstore.connect.go
│   │   └── buf.gen.yaml       # Buf 代码生成配置
│   ├── go.mod
│   ├── go.sum
│   └── Makefile
├── frontend/                   # Next.js 前端应用
│   ├── src/
│   │   ├── app/
│   │   │   ├── layout.tsx
│   │   │   ├── page.tsx       # 主页面
│   │   │   └── globals.css
│   │   ├── components/
│   │   │   ├── SetOperation.tsx   # Set 操作组件
│   │   │   ├── GetOperation.tsx   # Get 操作组件
│   │   │   └── ui/            # 通用 UI 组件
│   │   ├── lib/
│   │   │   └── client.ts      # ConnectRPC 客户端配置
│   │   └── proto/             # 前端 proto 生成文件
│   │       └── kvstore/
│   │           └── v1/
│   │               ├── kvstore_pb.ts
│   │               └── kvstore_connect.ts
│   ├── package.json
│   ├── next.config.js
│   ├── tailwind.config.js
│   ├── tsconfig.json
│   └── buf.gen.yaml
├── proto/                      # 共享 Proto 文件
│   └── kvstore/
│       └── v1/
│           └── kvstore.proto
├── buf.yaml                    # Buf 工作区配置
└── README.md
```

## 开发步骤详解

### 第一步：项目初始化

```bash
# 创建项目根目录
mkdir kvstore-project
cd kvstore-project

# 创建目录结构
mkdir -p backend/{cmd/server,internal/{service,store},proto/kvstore/v1}
mkdir -p frontend/src/{app,components,lib,proto/kvstore/v1}
mkdir -p proto/kvstore/v1
```

### 第二步：Protocol Buffers 定义

创建 `proto/kvstore/v1/kvstore.proto`：

```protobuf
syntax = "proto3";

package kvstore.v1;

option go_package = "github.com/yourname/kvstore/proto/kvstore/v1;kvstorev1";

// 键值存储服务定义
service KVStoreService {
  // 设置键值对
  rpc Set(SetRequest) returns (SetResponse);
  // 获取键对应的值
  rpc Get(GetRequest) returns (GetResponse);
}

// Set 请求
message SetRequest {
  string key = 1;
  string value = 2;
}

// Set 响应
message SetResponse {
  bool success = 1;
  string message = 2;
}

// Get 请求
message GetRequest {
  string key = 1;
}

// Get 响应
message GetResponse {
  bool found = 1;
  string value = 2;
  string message = 3;
}
```

### 第三步：Buf 配置

创建根目录下的 `buf.yaml`：

```yaml
version: v1
directories:
  - proto
lint:
  use:
    - DEFAULT
breaking:
  use:
    - FILE
```

创建后端的 `backend/buf.gen.yaml`：

```yaml
version: v1
plugins:
  - plugin: buf.build/protocolbuffers/go
    out: .
    opt:
      - paths=source_relative
  - plugin: buf.build/connectrpc/go
    out: .
    opt:
      - paths=source_relative
```

创建前端的 `frontend/buf.gen.yaml`：

```yaml
version: v1
plugins:
  - plugin: buf.build/protocolbuffers/es
    out: src
    opt:
      - target=ts
  - plugin: buf.build/connectrpc/es
    out: src
    opt:
      - target=ts
```

### 第四步：后端实现

#### 4.1 Go Module 初始化

```bash
cd backend
go mod init github.com/yourname/kvstore-backend
go get connectrpc.com/connect
go get golang.org/x/net/http2
go get golang.org/x/net/http2/h2c
```

#### 4.2 内存存储实现

`backend/internal/store/memory.go`：

```go
package store

import (
    "sync"
)

// MemoryStore 内存键值存储
type MemoryStore struct {
    data map[string]string
    mu   sync.RWMutex
}

// NewMemoryStore 创建新的内存存储实例
func NewMemoryStore() *MemoryStore {
    return &MemoryStore{
        data: make(map[string]string),
    }
}

// Set 设置键值对
func (m *MemoryStore) Set(key, value string) error {
    m.mu.Lock()
    defer m.mu.Unlock()
    m.data[key] = value
    return nil
}

// Get 获取键对应的值
func (m *MemoryStore) Get(key string) (string, bool) {
    m.mu.RLock()
    defer m.mu.RUnlock()
    value, exists := m.data[key]
    return value, exists
}
```

#### 4.3 服务实现

`backend/internal/service/kvstore.go`：

```go
package service

import (
    "context"
    "fmt"

    "connectrpc.com/connect"
    kvstorev1 "github.com/yourname/kvstore-backend/proto/kvstore/v1"
    "github.com/yourname/kvstore-backend/internal/store"
)

// KVStoreService 实现键值存储服务
type KVStoreService struct {
    store *store.MemoryStore
}

// NewKVStoreService 创建新的键值存储服务
func NewKVStoreService() *KVStoreService {
    return &KVStoreService{
        store: store.NewMemoryStore(),
    }
}

// Set 实现设置键值对的方法
func (s *KVStoreService) Set(
    ctx context.Context,
    req *connect.Request[kvstorev1.SetRequest],
) (*connect.Response[kvstorev1.SetResponse], error) {
    if req.Msg.Key == "" {
        return nil, connect.NewError(
            connect.CodeInvalidArgument,
            fmt.Errorf("key cannot be empty"),
        )
    }

    err := s.store.Set(req.Msg.Key, req.Msg.Value)
    if err != nil {
        return nil, connect.NewError(
            connect.CodeInternal,
            fmt.Errorf("failed to set key-value pair: %w", err),
        )
    }

    return connect.NewResponse(&kvstorev1.SetResponse{
        Success: true,
        Message: "Key-value pair set successfully",
    }), nil
}

// Get 实现获取键值的方法
func (s *KVStoreService) Get(
    ctx context.Context,
    req *connect.Request[kvstorev1.GetRequest],
) (*connect.Response[kvstorev1.GetResponse], error) {
    if req.Msg.Key == "" {
        return nil, connect.NewError(
            connect.CodeInvalidArgument,
            fmt.Errorf("key cannot be empty"),
        )
    }

    value, found := s.store.Get(req.Msg.Key)
    if !found {
        return connect.NewResponse(&kvstorev1.GetResponse{
            Found:   false,
            Value:   "",
            Message: "Key not found",
        }), nil
    }

    return connect.NewResponse(&kvstorev1.GetResponse{
        Found:   true,
        Value:   value,
        Message: "Key found",
    }), nil
}
```

#### 4.4 服务器入口

`backend/cmd/server/main.go`：

```go
package main

import (
    "fmt"
    "log"
    "net/http"

    "connectrpc.com/connect"
    "golang.org/x/net/http2"
    "golang.org/x/net/http2/h2c"

    "github.com/yourname/kvstore-backend/internal/service"
    "github.com/yourname/kvstore-backend/proto/kvstore/v1/kvstoreconnect"
)

func main() {
    // 创建服务实例
    kvService := service.NewKVStoreService()

    // 创建 HTTP 处理器
    mux := http.NewServeMux()
    path, handler := kvstoreconnect.NewKVStoreServiceHandler(kvService)
    mux.Handle(path, handler)

    // 添加 CORS 中间件
    corsHandler := addCORS(mux)

    // 启动服务器
    addr := ":8080"
    fmt.Printf("KVStore server starting on %s\n", addr)
    log.Fatal(http.ListenAndServe(
        addr,
        h2c.NewHandler(corsHandler, &http2.Server{}),
    ))
}

// addCORS 添加 CORS 头部
func addCORS(h http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Access-Control-Allow-Origin", "*")
        w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
        w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Connect-Protocol-Version, Connect-Timeout-Ms")
        
        if r.Method == "OPTIONS" {
            w.WriteHeader(http.StatusOK)
            return
        }
        
        h.ServeHTTP(w, r)
    })
}
```

### 第五步：前端实现

#### 5.1 Next.js 项目初始化

```bash
cd frontend
npm init -y
npm install next@latest react@latest react-dom@latest typescript @types/react @types/node
npm install @connectrpc/connect @connectrpc/connect-web
npm install tailwindcss postcss autoprefixer
npm install -D @types/react-dom
npx tailwindcss init -p
```

#### 5.2 Next.js 配置

`frontend/next.config.js`：

```javascript
/** @type {import('next').NextConfig} */
const nextConfig = {
  experimental: {
    appDir: true,
  },
}

module.exports = nextConfig
```

`frontend/package.json`：

```json
{
  "name": "kvstore-frontend",
  "version": "0.1.0",
  "private": true,
  "scripts": {
    "dev": "next dev",
    "build": "next build",
    "start": "next start",
    "lint": "next lint",
    "gen": "buf generate ../proto"
  },
  "dependencies": {
    "@connectrpc/connect": "^1.4.0",
    "@connectrpc/connect-web": "^1.4.0",
    "next": "14.0.0",
    "react": "^18",
    "react-dom": "^18",
    "typescript": "^5"
  }
}
```

#### 5.3 ConnectRPC 客户端配置

`frontend/src/lib/client.ts`：

```typescript
import { createConnectTransport } from "@connectrpc/connect-web";
import { createPromiseClient } from "@connectrpc/connect";
import { KVStoreService } from "../proto/kvstore/v1/kvstore_connect";

// 创建传输层
const transport = createConnectTransport({
  baseUrl: "http://localhost:8080",
});

// 创建客户端
export const kvClient = createPromiseClient(KVStoreService, transport);
```

#### 5.4 React 组件

`frontend/src/components/SetOperation.tsx`：

```tsx
"use client";

import { useState } from "react";
import { kvClient } from "../lib/client";

export default function SetOperation() {
  const [key, setKey] = useState("");
  const [value, setValue] = useState("");
  const [result, setResult] = useState<string>("");
  const [loading, setLoading] = useState(false);

  const handleSet = async () => {
    if (!key.trim()) {
      setResult("Error: Key cannot be empty");
      return;
    }

    setLoading(true);
    try {
      const response = await kvClient.set({ key, value });
      setResult(response.success ? "✅ " + response.message : "❌ " + response.message);
      setKey("");
      setValue("");
    } catch (error) {
      setResult("❌ Error: " + (error as Error).message);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="bg-white p-6 rounded-lg shadow-md">
      <h2 className="text-xl font-bold mb-4 text-gray-800">Set Operation</h2>
      <div className="space-y-4">
        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">
            Key
          </label>
          <input
            type="text"
            value={key}
            onChange={(e) => setKey(e.target.value)}
            className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
            placeholder="Enter key..."
          />
        </div>
        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">
            Value
          </label>
          <input
            type="text"
            value={value}
            onChange={(e) => setValue(e.target.value)}
            className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
            placeholder="Enter value..."
          />
        </div>
        <button
          onClick={handleSet}
          disabled={loading}
          className="w-full bg-blue-500 hover:bg-blue-600 disabled:bg-blue-300 text-white font-bold py-2 px-4 rounded transition-colors"
        >
          {loading ? "Setting..." : "Set"}
        </button>
        {result && (
          <div className="mt-3 p-3 bg-gray-50 rounded border">
            <p className="text-sm">{result}</p>
          </div>
        )}
      </div>
    </div>
  );
}
```

`frontend/src/components/GetOperation.tsx`：

```tsx
"use client";

import { useState } from "react";
import { kvClient } from "../lib/client";

export default function GetOperation() {
  const [key, setKey] = useState("");
  const [result, setResult] = useState<string>("");
  const [loading, setLoading] = useState(false);

  const handleGet = async () => {
    if (!key.trim()) {
      setResult("Error: Key cannot be empty");
      return;
    }

    setLoading(true);
    try {
      const response = await kvClient.get({ key });
      if (response.found) {
        setResult(`✅ Found: ${response.value}`);
      } else {
        setResult("❌ " + response.message);
      }
    } catch (error) {
      setResult("❌ Error: " + (error as Error).message);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="bg-white p-6 rounded-lg shadow-md">
      <h2 className="text-xl font-bold mb-4 text-gray-800">Get Operation</h2>
      <div className="space-y-4">
        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">
            Key
          </label>
          <input
            type="text"
            value={key}
            onChange={(e) => setKey(e.target.value)}
            className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-green-500"
            placeholder="Enter key to search..."
          />
        </div>
        <button
          onClick={handleGet}
          disabled={loading}
          className="w-full bg-green-500 hover:bg-green-600 disabled:bg-green-300 text-white font-bold py-2 px-4 rounded transition-colors"
        >
          {loading ? "Getting..." : "Get"}
        </button>
        {result && (
          <div className="mt-3 p-3 bg-gray-50 rounded border">
            <p className="text-sm">{result}</p>
          </div>
        )}
      </div>
    </div>
  );
}
```

#### 5.5 主页面

`frontend/src/app/page.tsx`：

```tsx
import SetOperation from "../components/SetOperation";
import GetOperation from "../components/GetOperation";

export default function Home() {
  return (
    <main className="min-h-screen bg-gray-100 py-8">
      <div className="container mx-auto px-4">
        <h1 className="text-3xl font-bold text-center mb-8 text-gray-900">
          KVStore - 键值存储系统
        </h1>
        <div className="grid md:grid-cols-2 gap-6 max-w-4xl mx-auto">
          <SetOperation />
          <GetOperation />
        </div>
      </div>
    </main>
  );
}
```

### 第六步：构建和运行

#### 6.1 安装 Buf

```bash
# 使用 Homebrew (macOS/Linux)
brew install bufbuild/buf/buf

# 或下载二进制文件
curl -sSL https://github.com/bufbuild/buf/releases/latest/download/buf-$(uname -s)-$(uname -m) -o /usr/local/bin/buf
chmod +x /usr/local/bin/buf
```

#### 6.2 生成代码

```bash
# 在项目根目录执行
buf generate proto

# 为后端生成代码
cd backend
buf generate ../proto

# 为前端生成代码
cd ../frontend
npm run gen
```

#### 6.3 启动服务

```bash
# 启动后端 (终端1)
cd backend
go run cmd/server/main.go

# 启动前端 (终端2)
cd frontend
npm run dev
```

## 使用说明

1. **后端服务**：在 `http://localhost:8080` 提供 ConnectRPC 服务
2. **前端界面**：在 `http://localhost:3000` 提供 Web 界面
3. **操作流程**：
   - 在 Set 操作区输入键和值，点击 "Set" 按钮存储
   - 在 Get 操作区输入键，点击 "Get" 按钮查询
   - 界面实时显示操作结果

## 扩展建议

1. **数据持久化**：添加文件或数据库存储
2. **认证授权**：集成 JWT 或 OAuth
3. **监控日志**：添加 Prometheus + Grafana
4. **部署容器化**：使用 Docker 和 Kubernetes
5. **测试覆盖**：单元测试和集成测试
6. **批量操作**：支持批量 Set/Get 操作
7. **TTL 支持**：键值过期时间设置

## 常见问题

**Q: 为什么选择 ConnectRPC？**
A: ConnectRPC 提供类型安全、高性能的 RPC 通信，比 REST API 更高效，比 gRPC 更简单。

**Q: 数据重启后丢失怎么办？**
A: 当前是内存存储，重启会丢失。可以扩展为持久化存储。

**Q: 如何处理并发访问？**
A: 代码中使用了 `sync.RWMutex` 来保证线程安全。

**Q: 前端打包部署注意什么？**
A: 需要配置正确的后端 API 地址，可以使用环境变量管理。