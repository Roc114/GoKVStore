package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	"connectrpc.com/connect"
	"github.com/Roc114/kvstore-backend/internal/store"
)

// KVStoreService 实现键值存储服务
type KVStoreService struct {
	store *store.MemoryStore
	mu    sync.RWMutex // 保护服务状态的读写锁
	
	// 连接池管理
	connectionPool *ConnectionPool
	
	// 请求统计
	requestCount   int64
	lastRequestAt  time.Time
	startTime      time.Time // 服务启动时间
	statsMutex     sync.RWMutex
}

// NewKVStoreService 创建新的键值存储服务
func NewKVStoreService() *KVStoreService {
	now := time.Now()
	return &KVStoreService{
		store:            store.NewMemoryStore(),
		connectionPool:   NewConnectionPool(1000, 30*time.Second),
		lastRequestAt:    now,
		startTime:        now, // 记录服务启动时间
	}
}

// Set 实现设置键值对的方法
func (s *KVStoreService) Set(
	ctx context.Context,
	req *connect.Request[SetRequest],
) (*connect.Response[SetResponse], error) {
	// 尝试获取连接
	acquired, err := s.connectionPool.Acquire(ctx)
	if err != nil {
		return nil, connect.NewError(
			connect.CodeUnavailable,
			fmt.Errorf("service unavailable: %w", err),
		)
	}
	if !acquired {
		return nil, connect.NewError(
			connect.CodeUnavailable,
			fmt.Errorf("service is at maximum capacity"),
		)
	}
	defer s.connectionPool.Release()
	
	// 更新请求统计
	s.updateStats()
	
	// 参数验证
	if req.Msg.Key == "" {
		return nil, connect.NewError(
			connect.CodeInvalidArgument,
			fmt.Errorf("key cannot be empty"),
		)
	}

	// 使用读写锁保护存储操作
	s.mu.RLock()
	err = s.store.Set(req.Msg.Key, req.Msg.Value)
	s.mu.RUnlock()
	
	if err != nil {
		return nil, connect.NewError(
			connect.CodeInternal,
			fmt.Errorf("failed to set key-value pair: %w", err),
		)
	}

	return connect.NewResponse(&SetResponse{
		Success: true,
		Message: "Key-value pair set successfully",
	}), nil
}

// Get 实现获取键值的方法
func (s *KVStoreService) Get(
	ctx context.Context,
	req *connect.Request[GetRequest],
) (*connect.Response[GetResponse], error) {
	// 尝试获取连接
	acquired, err := s.connectionPool.Acquire(ctx)
	if err != nil {
		return nil, connect.NewError(
			connect.CodeUnavailable,
			fmt.Errorf("service unavailable: %w", err),
		)
	}
	if !acquired {
		return nil, connect.NewError(
			connect.CodeUnavailable,
			fmt.Errorf("service is at maximum capacity"),
		)
	}
	defer s.connectionPool.Release()
	
	// 更新请求统计
	s.updateStats()
	
	// 参数验证
	if req.Msg.Key == "" {
		return nil, connect.NewError(
			connect.CodeInvalidArgument,
			fmt.Errorf("key cannot be empty"),
		)
	}

	// 使用读写锁保护存储操作
	s.mu.RLock()
	value, found := s.store.Get(req.Msg.Key)
	s.mu.RUnlock()
	
	if !found {
		return connect.NewResponse(&GetResponse{
			Found:   false,
			Value:   "",
			Message: "Key not found",
		}), nil
	}

	return connect.NewResponse(&GetResponse{
		Found:   true,
		Value:   value,
		Message: "Key found",
	}), nil
}

// GetStats 获取服务统计信息
func (s *KVStoreService) GetStats() map[string]interface{} {
	s.statsMutex.RLock()
	defer s.statsMutex.RUnlock()
	
	// 获取连接池统计
	poolStats := s.connectionPool.GetStats()
	
	// 获取存储统计
	storeStats := s.store.GetStats()
	
	// 计算运行时间（秒数取整）
	uptimeSeconds := int(time.Since(s.startTime).Seconds())
	
	// 合并统计信息
	stats := map[string]interface{}{
		"total_requests":    s.requestCount,
		"last_request_at":   s.lastRequestAt.Format(time.RFC3339),
		"uptime":           uptimeSeconds,
	}
	
	// 添加连接池统计
	for k, v := range poolStats {
		stats["pool_"+k] = v
	}
	
	// 添加存储统计
	for k, v := range storeStats {
		stats["store_"+k] = v
	}
	
	return stats
}

// updateStats 更新请求统计信息
func (s *KVStoreService) updateStats() {
	s.statsMutex.Lock()
	defer s.statsMutex.Unlock()
	
	s.requestCount++
	s.lastRequestAt = time.Now()
}

// SetMaxConnections 设置最大并发连接数
func (s *KVStoreService) SetMaxConnections(max int32) {
	s.connectionPool.SetMaxConnections(max)
}

// GetMaxConnections 获取最大并发连接数
func (s *KVStoreService) GetMaxConnections() int32 {
	return s.connectionPool.GetMaxConnections()
}

// SetConnectionTimeout 设置连接超时时间
func (s *KVStoreService) SetConnectionTimeout(timeout time.Duration) {
	s.connectionPool.SetTimeout(timeout)
}

// GetConnectionTimeout 获取连接超时时间
func (s *KVStoreService) GetConnectionTimeout() time.Duration {
	return s.connectionPool.GetTimeout()
}

// GetConnectionPoolStats 获取连接池统计信息
func (s *KVStoreService) GetConnectionPoolStats() map[string]interface{} {
	return s.connectionPool.GetStats()
}

// GetKeys 获取所有键
func (s *KVStoreService) GetKeys() []string {
	return s.store.GetKeys()
}

// 临时定义消息类型，等待 protobuf 生成后替换
type SetRequest struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type SetResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

type GetRequest struct {
	Key string `json:"key"`
}

type GetResponse struct {
	Found   bool   `json:"found"`
	Value   string `json:"value"`
	Message string `json:"message"`
}
