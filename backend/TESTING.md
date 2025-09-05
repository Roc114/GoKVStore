# 后端测试指南

本文档描述了如何运行后端的单元测试以及测试覆盖的内容。

## 🧪 测试概述

后端包含两个主要模块的测试：

### 1. Service 层测试 (`internal/service/kvstore_test.go`)
- **测试覆盖率**: 92.3%
- **测试内容**: KVStoreService 的 Set 和 Get 方法
- **测试场景**: 正常操作、错误处理、集成测试、并发测试

### 2. Store 层测试 (`internal/store/memory_test.go`)
- **测试覆盖率**: 100%
- **测试内容**: MemoryStore 的 Set 和 Get 方法
- **测试场景**: 基本操作、边界情况、并发安全、性能测试

## 🚀 运行测试

### 使用 Makefile（推荐）

```bash
# 运行所有测试
make test

# 运行测试并生成覆盖率报告
make test-coverage
```

### 直接使用 Go 命令

```bash
# 进入后端目录
cd backend

# 运行所有测试
go test ./... -v

# 运行特定包的测试
go test ./internal/service -v
go test ./internal/store -v

# 运行测试并显示覆盖率
go test ./... -cover

# 生成覆盖率报告
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out -o coverage.html
```

## 📊 测试覆盖率

### Service 层 (92.3%)
- ✅ Set 方法: 100%
- ✅ Get 方法: 100%
- ✅ 错误处理: 100%
- ✅ 集成测试: 100%
- ✅ 并发测试: 100%

### Store 层 (100%)
- ✅ Set 方法: 100%
- ✅ Get 方法: 100%
- ✅ 并发安全: 100%
- ✅ 边界情况: 100%
- ✅ 性能测试: 100%

## 🧩 测试场景详解

### Service 层测试场景

#### Set 方法测试
1. **正常设置键值对**: 验证基本的设置功能
2. **空键错误处理**: 验证空键返回 InvalidArgument 错误
3. **设置空值**: 验证空值可以正常设置
4. **特殊字符**: 验证特殊字符的处理

#### Get 方法测试
1. **获取存在的键**: 验证能正确获取已存储的值
2. **获取不存在的键**: 验证返回 "Key not found"
3. **空键错误处理**: 验证空键返回 InvalidArgument 错误
4. **获取空值**: 验证空值的获取

#### 集成测试
1. **设置后获取**: 验证完整的操作流程
2. **覆盖操作**: 验证键值对的更新机制

#### 并发测试
1. **并发设置**: 验证多goroutine并发设置的安全性
2. **并发读写**: 验证读写操作的线程安全

### Store 层测试场景

#### 基本操作测试
1. **创建存储**: 验证存储实例的正确初始化
2. **设置键值对**: 验证基本的存储功能
3. **获取键值对**: 验证基本的获取功能

#### 边界情况测试
1. **空字符串**: 验证空键和空值的处理
2. **特殊字符**: 验证特殊字符的存储
3. **中文字符**: 验证Unicode字符的支持
4. **长字符串**: 验证长字符串的处理

#### 并发安全测试
1. **并发设置**: 100个goroutine并发设置
2. **并发读写**: 50个goroutine并发读写
3. **大量数据**: 1000个键值对的并发操作

#### 性能测试
1. **大量键值对**: 验证大量数据的处理性能
2. **内存使用**: 验证内存使用的合理性

## 🔧 测试依赖

测试使用以下依赖包：

```go
import (
    "github.com/stretchr/testify/assert"  // 断言库
    "github.com/stretchr/testify/require" // 必需断言库
)
```

## 📝 添加新测试

### 添加新的测试函数

```go
func TestNewFeature(t *testing.T) {
    t.Run("测试场景描述", func(t *testing.T) {
        // 测试代码
        result := someFunction()
        assert.Equal(t, expected, result)
    })
}
```

### 添加表驱动测试

```go
func TestFeature_TableDriven(t *testing.T) {
    tests := []struct {
        name     string
        input    string
        expected string
    }{
        {"正常情况", "input", "expected"},
        {"边界情况", "", ""},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := someFunction(tt.input)
            assert.Equal(t, tt.expected, result)
        })
    }
}
```

## 🚨 常见问题

### 1. 测试失败
- 检查测试环境是否正确
- 验证依赖是否正确安装
- 查看错误日志获取详细信息

### 2. 覆盖率低
- 检查是否有未测试的代码分支
- 添加边界情况的测试
- 验证错误处理路径是否被覆盖

### 3. 测试运行缓慢
- 检查是否有不必要的网络调用
- 优化测试数据的设置
- 考虑使用测试缓存

## 📈 持续改进

### 测试质量指标
- **覆盖率目标**: 90%+
- **测试执行时间**: < 30秒
- **测试稳定性**: 100% 通过率

### 定期维护
- 每月检查测试覆盖率
- 更新过时的测试用例
- 优化测试性能

---

💡 **提示**: 在开发新功能时，建议先编写测试，再实现功能（TDD方法）。
