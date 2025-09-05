package store

import (
	"fmt"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMemoryStore_NewMemoryStore(t *testing.T) {
	store := NewMemoryStore()
	assert.NotNil(t, store)
	assert.NotNil(t, store.data)
	assert.Equal(t, 0, len(store.data))
}

func TestMemoryStore_Set(t *testing.T) {
	tests := []struct {
		name    string
		key     string
		value   string
		wantErr bool
	}{
		{
			name:    "正常设置键值对",
			key:     "test_key",
			value:   "test_value",
			wantErr: false,
		},
		{
			name:    "设置空值",
			key:     "empty_value_key",
			value:   "",
			wantErr: false,
		},
		{
			name:    "设置特殊字符",
			key:     "key@#$%",
			value:   "value@#$%",
			wantErr: false,
		},
		{
			name:    "设置中文字符",
			key:     "中文键",
			value:   "中文值",
			wantErr: false,
		},
		{
			name:    "设置长字符串",
			key:     "long_key",
			value:   "这是一个很长的字符串值，用来测试长字符串的存储和获取功能是否正常工作",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := NewMemoryStore()
			
			err := store.Set(tt.key, tt.value)
			
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				// 验证值是否被正确存储
				storedValue, found := store.Get(tt.key)
				assert.True(t, found)
				assert.Equal(t, tt.value, storedValue)
			}
		})
	}
}

func TestMemoryStore_Get(t *testing.T) {
	tests := []struct {
		name          string
		key           string
		setupStore    func(*MemoryStore)
		expectedValue string
		expectedFound bool
	}{
		{
			name: "获取存在的键",
			key:  "existing_key",
			setupStore: func(s *MemoryStore) {
				s.Set("existing_key", "existing_value")
			},
			expectedValue: "existing_value",
			expectedFound: true,
		},
		{
			name:          "获取不存在的键",
			key:           "non_existing_key",
			setupStore:    func(s *MemoryStore) {},
			expectedValue: "",
			expectedFound: false,
		},
		{
			name: "获取空值",
			key:  "empty_value_key",
			setupStore: func(s *MemoryStore) {
				s.Set("empty_value_key", "")
			},
			expectedValue: "",
			expectedFound: true,
		},
		{
			name: "获取覆盖后的值",
			key:  "overwrite_key",
			setupStore: func(s *MemoryStore) {
				s.Set("overwrite_key", "first_value")
				s.Set("overwrite_key", "second_value")
			},
			expectedValue: "second_value",
			expectedFound: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := NewMemoryStore()
			tt.setupStore(store)
			
			value, found := store.Get(tt.key)
			
			assert.Equal(t, tt.expectedValue, value)
			assert.Equal(t, tt.expectedFound, found)
		})
	}
}

func TestMemoryStore_Integration(t *testing.T) {
	t.Run("设置后获取相同的键值对", func(t *testing.T) {
		store := NewMemoryStore()
		
		// 设置键值对
		err := store.Set("integration_key", "integration_value")
		assert.NoError(t, err)
		
		// 获取相同的键值对
		value, found := store.Get("integration_key")
		assert.True(t, found)
		assert.Equal(t, "integration_value", value)
	})
	
	t.Run("覆盖已存在的键值对", func(t *testing.T) {
		store := NewMemoryStore()
		
		// 第一次设置
		err := store.Set("overwrite_key", "first_value")
		assert.NoError(t, err)
		
		// 验证第一次设置
		value, found := store.Get("overwrite_key")
		assert.True(t, found)
		assert.Equal(t, "first_value", value)
		
		// 第二次设置，覆盖第一次的值
		err = store.Set("overwrite_key", "second_value")
		assert.NoError(t, err)
		
		// 验证第二次设置
		value, found = store.Get("overwrite_key")
		assert.True(t, found)
		assert.Equal(t, "second_value", value)
	})
	
	t.Run("多个键值对操作", func(t *testing.T) {
		store := NewMemoryStore()
		
		// 设置多个键值对
		testData := map[string]string{
			"key1": "value1",
			"key2": "value2",
			"key3": "value3",
		}
		
		for key, value := range testData {
			err := store.Set(key, value)
			assert.NoError(t, err)
		}
		
		// 验证所有键值对
		for key, expectedValue := range testData {
			value, found := store.Get(key)
			assert.True(t, found, "键 %s 应该存在", key)
			assert.Equal(t, expectedValue, value, "键 %s 的值应该匹配", key)
		}
		
		// 验证不存在的键
		value, found := store.Get("non_existing_key")
		assert.False(t, found)
		assert.Equal(t, "", value)
	})
}

func TestMemoryStore_Concurrent(t *testing.T) {
	t.Run("并发设置和获取", func(t *testing.T) {
		store := NewMemoryStore()
		const numGoroutines = 100
		
		// 并发设置
		var wg sync.WaitGroup
		for i := 0; i < numGoroutines; i++ {
			wg.Add(1)
			go func(index int) {
				defer wg.Done()
				
				key := fmt.Sprintf("concurrent_key_%d", index)
				value := fmt.Sprintf("concurrent_value_%d", index)
				
				err := store.Set(key, value)
				assert.NoError(t, err)
			}(i)
		}
		
		wg.Wait()
		
		// 验证所有值都被正确设置
		for i := 0; i < numGoroutines; i++ {
			key := fmt.Sprintf("concurrent_key_%d", i)
			expectedValue := fmt.Sprintf("concurrent_value_%d", i)
			
			value, found := store.Get(key)
			assert.True(t, found, "键 %s 应该存在", key)
			assert.Equal(t, expectedValue, value, "键 %s 的值应该匹配", key)
		}
	})
	
	t.Run("并发读写", func(t *testing.T) {
		store := NewMemoryStore()
		const numGoroutines = 50
		
		// 启动读goroutine
		var wg sync.WaitGroup
		for i := 0; i < numGoroutines; i++ {
			wg.Add(1)
			go func(index int) {
				defer wg.Done()
				
				key := fmt.Sprintf("read_key_%d", index)
				_, found := store.Get(key)
				// 在并发情况下，某些键可能不存在，这是正常的
				_ = found
			}(i)
		}
		
		// 启动写goroutine
		for i := 0; i < numGoroutines; i++ {
			wg.Add(1)
			go func(index int) {
				defer wg.Done()
				
				key := fmt.Sprintf("write_key_%d", index)
				value := fmt.Sprintf("write_value_%d", index)
				
				err := store.Set(key, value)
				assert.NoError(t, err)
			}(i)
		}
		
		wg.Wait()
		
		// 验证写入的值
		for i := 0; i < numGoroutines; i++ {
			key := fmt.Sprintf("write_key_%d", i)
			expectedValue := fmt.Sprintf("write_value_%d", i)
			
			value, found := store.Get(key)
			assert.True(t, found, "键 %s 应该存在", key)
			assert.Equal(t, expectedValue, value, "键 %s 的值应该匹配", key)
		}
	})
}

func TestMemoryStore_EdgeCases(t *testing.T) {
	t.Run("大量键值对", func(t *testing.T) {
		store := NewMemoryStore()
		const numKeys = 1000
		
		// 设置大量键值对
		for i := 0; i < numKeys; i++ {
			key := fmt.Sprintf("bulk_key_%d", i)
			value := fmt.Sprintf("bulk_value_%d", i)
			
			err := store.Set(key, value)
			assert.NoError(t, err)
		}
		
		// 验证所有键值对
		for i := 0; i < numKeys; i++ {
			key := fmt.Sprintf("bulk_key_%d", i)
			expectedValue := fmt.Sprintf("bulk_value_%d", i)
			
			value, found := store.Get(key)
			assert.True(t, found, "键 %s 应该存在", key)
			assert.Equal(t, expectedValue, value, "键 %s 的值应该匹配", key)
		}
	})
	
	t.Run("空字符串键值", func(t *testing.T) {
		store := NewMemoryStore()
		
		// 设置空字符串作为键（虽然不推荐，但应该能处理）
		err := store.Set("", "empty_key_value")
		assert.NoError(t, err)
		
		// 获取空字符串键
		value, found := store.Get("")
		assert.True(t, found)
		assert.Equal(t, "empty_key_value", value)
	})
	
	t.Run("Unicode字符", func(t *testing.T) {
		store := NewMemoryStore()
		
		// 设置包含Unicode字符的键值对
		unicodeKey := "🔑key🔑"
		unicodeValue := "🌟value🌟"
		
		err := store.Set(unicodeKey, unicodeValue)
		assert.NoError(t, err)
		
		// 获取Unicode键值对
		value, found := store.Get(unicodeKey)
		assert.True(t, found)
		assert.Equal(t, unicodeValue, value)
	})
}
