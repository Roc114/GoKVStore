package service

import (
	"context"
	"sync"
	"sync/atomic"
	"time"
)

// ConnectionPool 连接池管理器
type ConnectionPool struct {
	mu              sync.RWMutex
	maxConnections  int32
	activeConnections int32
	connectionChan  chan struct{}
	
	// 统计信息
	totalConnections int64
	rejectedConnections int64
	lastConnectionAt time.Time
	statsMutex       sync.RWMutex
	
	// 配置
	timeout time.Duration
}

// NewConnectionPool 创建新的连接池
func NewConnectionPool(maxConnections int32, timeout time.Duration) *ConnectionPool {
	if maxConnections <= 0 {
		maxConnections = 1000 // 默认值
	}
	if timeout <= 0 {
		timeout = 30 * time.Second // 默认30秒超时
	}
	
	return &ConnectionPool{
		maxConnections:  maxConnections,
		connectionChan:  make(chan struct{}, maxConnections),
		timeout:         timeout,
		lastConnectionAt: time.Now(),
	}
}

// Acquire 获取连接
func (cp *ConnectionPool) Acquire(ctx context.Context) (bool, error) {
	// 检查是否超过最大连接数
	if atomic.LoadInt32(&cp.activeConnections) >= cp.maxConnections {
		atomic.AddInt64(&cp.rejectedConnections, 1)
		return false, nil
	}
	
	// 尝试获取连接
	select {
	case cp.connectionChan <- struct{}{}:
		atomic.AddInt32(&cp.activeConnections, 1)
		atomic.AddInt64(&cp.totalConnections, 1)
		
		cp.statsMutex.Lock()
		cp.lastConnectionAt = time.Now()
		cp.statsMutex.Unlock()
		
		return true, nil
		
	case <-ctx.Done():
		return false, ctx.Err()
		
	case <-time.After(cp.timeout):
		atomic.AddInt64(&cp.rejectedConnections, 1)
		return false, nil
	}
}

// Release 释放连接
func (cp *ConnectionPool) Release() {
	if atomic.LoadInt32(&cp.activeConnections) > 0 {
		atomic.AddInt32(&cp.activeConnections, -1)
		<-cp.connectionChan
	}
}

// GetStats 获取连接池统计信息
func (cp *ConnectionPool) GetStats() map[string]interface{} {
	cp.statsMutex.RLock()
	defer cp.statsMutex.RUnlock()
	
	return map[string]interface{}{
		"max_connections":      cp.maxConnections,
		"active_connections":   atomic.LoadInt32(&cp.activeConnections),
		"total_connections":    atomic.LoadInt64(&cp.totalConnections),
		"rejected_connections": atomic.LoadInt64(&cp.rejectedConnections),
		"last_connection_at":   cp.lastConnectionAt.Format(time.RFC3339),
		"timeout":              cp.timeout.String(),
	}
}

// SetMaxConnections 设置最大连接数
func (cp *ConnectionPool) SetMaxConnections(max int32) {
	cp.mu.Lock()
	defer cp.mu.Unlock()
	
			if max > 0 && max != cp.maxConnections {
			cp.maxConnections = max
		
		// 重新创建连接通道
		oldChan := cp.connectionChan
		cp.connectionChan = make(chan struct{}, max)
		
		// 迁移现有连接
		close(oldChan)
		for range oldChan {
			if atomic.LoadInt32(&cp.activeConnections) < max {
				cp.connectionChan <- struct{}{}
			} else {
				atomic.AddInt32(&cp.activeConnections, -1)
			}
		}
	}
}

// GetMaxConnections 获取最大连接数
func (cp *ConnectionPool) GetMaxConnections() int32 {
	cp.mu.RLock()
	defer cp.mu.RUnlock()
	return cp.maxConnections
}

// SetTimeout 设置超时时间
func (cp *ConnectionPool) SetTimeout(timeout time.Duration) {
	cp.mu.Lock()
	defer cp.mu.Unlock()
	
	if timeout > 0 {
		cp.timeout = timeout
	}
}

// GetTimeout 获取超时时间
func (cp *ConnectionPool) GetTimeout() time.Duration {
	cp.mu.RLock()
	defer cp.mu.RUnlock()
	return cp.timeout
}

// IsFull 检查连接池是否已满
func (cp *ConnectionPool) IsFull() bool {
	return atomic.LoadInt32(&cp.activeConnections) >= cp.maxConnections
}

// GetAvailableConnections 获取可用连接数
func (cp *ConnectionPool) GetAvailableConnections() int32 {
	return cp.maxConnections - atomic.LoadInt32(&cp.activeConnections)
}

// Reset 重置连接池统计
func (cp *ConnectionPool) Reset() {
	cp.statsMutex.Lock()
	defer cp.statsMutex.Unlock()
	
	atomic.StoreInt64(&cp.totalConnections, 0)
	atomic.StoreInt64(&cp.rejectedConnections, 0)
	cp.lastConnectionAt = time.Now()
}
