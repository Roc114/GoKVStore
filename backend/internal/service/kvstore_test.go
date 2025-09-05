package service

import (
	"context"
	"fmt"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestKVStoreService_Set(t *testing.T) {
	tests := []struct {
		name          string
		key           string
		value         string
		expectedError bool
		errorCode     connect.Code
	}{
		{
			name:          "正常设置键值对",
			key:           "test_key",
			value:         "test_value",
			expectedError: false,
		},
		{
			name:          "空键应该返回错误",
			key:           "",
			value:         "test_value",
			expectedError: true,
			errorCode:     connect.CodeInvalidArgument,
		},
		{
			name:          "设置空值",
			key:           "test_key",
			value:         "",
			expectedError: false,
		},
		{
			name:          "设置特殊字符",
			key:           "key@#$%",
			value:         "value@#$%",
			expectedError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewKVStoreService()
			req := &connect.Request[SetRequest]{
				Msg: &SetRequest{
					Key:   tt.key,
					Value: tt.value,
				},
			}

			resp, err := service.Set(context.Background(), req)

			if tt.expectedError {
				assert.Error(t, err)
				connectErr, ok := err.(*connect.Error)
				require.True(t, ok, "错误应该是connect.Error类型")
				assert.Equal(t, tt.errorCode, connectErr.Code())
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, resp)
				assert.True(t, resp.Msg.Success)
				assert.Equal(t, "Key-value pair set successfully", resp.Msg.Message)
			}
		})
	}
}

func TestKVStoreService_Get(t *testing.T) {
	tests := []struct {
		name          string
		key           string
		setupStore    func(*KVStoreService)
		expectedFound bool
		expectedValue string
		expectedError bool
		errorCode     connect.Code
	}{
		{
			name: "获取存在的键",
			key:  "existing_key",
			setupStore: func(s *KVStoreService) {
				s.store.Set("existing_key", "existing_value")
			},
			expectedFound: true,
			expectedValue: "existing_value",
			expectedError: false,
		},
		{
			name:          "获取不存在的键",
			key:           "non_existing_key",
			setupStore:    func(s *KVStoreService) {},
			expectedFound: false,
			expectedValue: "",
			expectedError: false,
		},
		{
			name:          "空键应该返回错误",
			key:           "",
			setupStore:    func(s *KVStoreService) {},
			expectedFound: false,
			expectedValue: "",
			expectedError: true,
			errorCode:     connect.CodeInvalidArgument,
		},
		{
			name: "获取空值",
			key:  "empty_value_key",
			setupStore: func(s *KVStoreService) {
				s.store.Set("empty_value_key", "")
			},
			expectedFound: true,
			expectedValue: "",
			expectedError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewKVStoreService()
			tt.setupStore(service)

			req := &connect.Request[GetRequest]{
				Msg: &GetRequest{
					Key: tt.key,
				},
			}

			resp, err := service.Get(context.Background(), req)

			if tt.expectedError {
				assert.Error(t, err)
				connectErr, ok := err.(*connect.Error)
				require.True(t, ok, "错误应该是connect.Error类型")
				assert.Equal(t, tt.errorCode, connectErr.Code())
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, resp)
				assert.Equal(t, tt.expectedFound, resp.Msg.Found)
				assert.Equal(t, tt.expectedValue, resp.Msg.Value)
				
				if tt.expectedFound {
					assert.Equal(t, "Key found", resp.Msg.Message)
				} else {
					assert.Equal(t, "Key not found", resp.Msg.Message)
				}
			}
		})
	}
}

func TestKVStoreService_Integration(t *testing.T) {
	t.Run("设置后获取相同的键值对", func(t *testing.T) {
		service := NewKVStoreService()
		
		// 设置键值对
		setReq := &connect.Request[SetRequest]{
			Msg: &SetRequest{
				Key:   "integration_key",
				Value: "integration_value",
			},
		}
		
		setResp, err := service.Set(context.Background(), setReq)
		assert.NoError(t, err)
		assert.True(t, setResp.Msg.Success)
		
		// 获取相同的键值对
		getReq := &connect.Request[GetRequest]{
			Msg: &GetRequest{
				Key: "integration_key",
			},
		}
		
		getResp, err := service.Get(context.Background(), getReq)
		assert.NoError(t, err)
		assert.True(t, getResp.Msg.Found)
		assert.Equal(t, "integration_value", getResp.Msg.Value)
	})
	
	t.Run("覆盖已存在的键值对", func(t *testing.T) {
		service := NewKVStoreService()
		
		// 第一次设置
		setReq1 := &connect.Request[SetRequest]{
			Msg: &SetRequest{
				Key:   "overwrite_key",
				Value: "first_value",
			},
		}
		
		_, err := service.Set(context.Background(), setReq1)
		assert.NoError(t, err)
		
		// 第二次设置，覆盖第一次的值
		setReq2 := &connect.Request[SetRequest]{
			Msg: &SetRequest{
				Key:   "overwrite_key",
				Value: "second_value",
			},
		}
		
		_, err = service.Set(context.Background(), setReq2)
		assert.NoError(t, err)
		
		// 获取值，应该是第二次设置的值
		getReq := &connect.Request[GetRequest]{
			Msg: &GetRequest{
				Key: "overwrite_key",
			},
		}
		
		getResp, err := service.Get(context.Background(), getReq)
		assert.NoError(t, err)
		assert.True(t, getResp.Msg.Found)
		assert.Equal(t, "second_value", getResp.Msg.Value)
	})
}

func TestKVStoreService_Concurrent(t *testing.T) {
	t.Run("并发设置和获取", func(t *testing.T) {
		service := NewKVStoreService()
		const numGoroutines = 10
		
		// 并发设置
		done := make(chan bool, numGoroutines)
		for i := 0; i < numGoroutines; i++ {
			go func(index int) {
				defer func() { done <- true }()
				
				key := fmt.Sprintf("concurrent_key_%d", index)
				value := fmt.Sprintf("concurrent_value_%d", index)
				
				req := &connect.Request[SetRequest]{
					Msg: &SetRequest{
						Key:   key,
						Value: value,
					},
				}
				
				resp, err := service.Set(context.Background(), req)
				assert.NoError(t, err)
				assert.True(t, resp.Msg.Success)
			}(i)
		}
		
		// 等待所有goroutine完成
		for i := 0; i < numGoroutines; i++ {
			<-done
		}
		
		// 验证所有值都被正确设置
		for i := 0; i < numGoroutines; i++ {
			key := fmt.Sprintf("concurrent_key_%d", i)
			expectedValue := fmt.Sprintf("concurrent_value_%d", i)
			
			req := &connect.Request[GetRequest]{
				Msg: &GetRequest{
					Key: key,
				},
			}
			
			resp, err := service.Get(context.Background(), req)
			assert.NoError(t, err)
			assert.True(t, resp.Msg.Found)
			assert.Equal(t, expectedValue, resp.Msg.Value)
		}
	})
}
