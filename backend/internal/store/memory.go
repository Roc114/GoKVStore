package store

import (
	"sync"
	"sync/atomic"
	"time"
)

// MemoryStore 内存键值存储
type MemoryStore struct {
	data map[string]string
	mu   sync.RWMutex
	
	// 统计信息
	readCount   int64
	writeCount  int64
	lastReadAt  time.Time
	lastWriteAt time.Time
	statsMutex  sync.RWMutex
	
	// 清理控制
	cleanupInterval time.Duration
	lastCleanup    time.Time
	cleanupMutex   sync.Mutex
}

// NewMemoryStore 创建新的内存存储实例
func NewMemoryStore() *MemoryStore {
	store := &MemoryStore{
		data:            make(map[string]string),
		cleanupInterval: 5 * time.Minute, // 5分钟清理一次
		lastCleanup:     time.Now(),
	}
	
	// 启动清理协程
	go store.cleanupRoutine()
	
	return store
}

// Set 设置键值对
func (m *MemoryStore) Set(key, value string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	m.data[key] = value
	
	// 更新统计信息
	m.updateWriteStats()
	
	return nil
}

// Get 获取键对应的值
func (m *MemoryStore) Get(key string) (string, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	value, exists := m.data[key]
	
	// 更新统计信息
	m.updateReadStats()
	
	return value, exists
}

// Delete 删除键值对
func (m *MemoryStore) Delete(key string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	if _, exists := m.data[key]; exists {
		delete(m.data, key)
		m.updateWriteStats()
		return true
	}
	return false
}

// Exists 检查键是否存在
func (m *MemoryStore) Exists(key string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	_, exists := m.data[key]
	m.updateReadStats()
	return exists
}

// GetKeys 获取所有键（返回副本）
func (m *MemoryStore) GetKeys() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	keys := make([]string, 0, len(m.data))
	for key := range m.data {
		keys = append(keys, key)
	}
	
	m.updateReadStats()
	return keys
}

// GetSize 获取存储的大小
func (m *MemoryStore) GetSize() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	return len(m.data)
}

// Clear 清空所有数据
func (m *MemoryStore) Clear() {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	m.data = make(map[string]string)
	m.updateWriteStats()
}

// BatchSet 批量设置键值对
func (m *MemoryStore) BatchSet(keyValues map[string]string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	for key, value := range keyValues {
		m.data[key] = value
	}
	
	m.updateWriteStats()
	return nil
}

// BatchGet 批量获取键值对
func (m *MemoryStore) BatchGet(keys []string) map[string]string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	result := make(map[string]string)
	for _, key := range keys {
		if value, exists := m.data[key]; exists {
			result[key] = value
		}
	}
	
	m.updateReadStats()
	return result
}

// GetStats 获取存储统计信息
func (m *MemoryStore) GetStats() map[string]interface{} {
	m.statsMutex.RLock()
	defer m.statsMutex.RUnlock()
	
	return map[string]interface{}{
		"total_keys":      len(m.data),
		"read_count":      atomic.LoadInt64(&m.readCount),
		"write_count":     atomic.LoadInt64(&m.writeCount),
		"last_read_at":    m.lastReadAt.Format(time.RFC3339),
		"last_write_at":   m.lastWriteAt.Format(time.RFC3339),
		"last_cleanup_at": m.lastCleanup.Format(time.RFC3339),
	}
}

// updateReadStats 更新读取统计
func (m *MemoryStore) updateReadStats() {
	atomic.AddInt64(&m.readCount, 1)
	
	m.statsMutex.Lock()
	m.lastReadAt = time.Now()
	m.statsMutex.Unlock()
}

// updateWriteStats 更新写入统计
func (m *MemoryStore) updateWriteStats() {
	atomic.AddInt64(&m.writeCount, 1)
	
	m.statsMutex.Lock()
	m.lastWriteAt = time.Now()
	m.statsMutex.Unlock()
}

// cleanupRoutine 定期清理协程
func (m *MemoryStore) cleanupRoutine() {
	ticker := time.NewTicker(m.cleanupInterval)
	defer ticker.Stop()
	
	for range ticker.C {
		m.cleanup()
	}
}

// cleanup 执行清理操作
func (m *MemoryStore) cleanup() {
	m.cleanupMutex.Lock()
	defer m.cleanupMutex.Unlock()
	
	// 这里可以添加一些清理逻辑，比如：
	// - 清理过期的键值对
	// - 压缩内存
	// - 记录清理统计
	
	m.lastCleanup = time.Now()
}

// SetCleanupInterval 设置清理间隔
func (m *MemoryStore) SetCleanupInterval(interval time.Duration) {
	m.cleanupMutex.Lock()
	defer m.cleanupMutex.Unlock()
	
	if interval > 0 {
		m.cleanupInterval = interval
	}
}
