package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"

	"github.com/Roc114/kvstore-backend/internal/service"
	"github.com/Roc114/kvstore-backend/internal/store"
)

func main() {
	// 创建存储实例
	kvStore := store.NewMemoryStore()
	
	// 创建服务实例
	kvService := service.NewKVStoreService()

	// 创建 HTTP 处理器
	mux := http.NewServeMux()
	
	// 添加 ConnectRPC 路由
	mux.Handle("/kvstore.v1.KVStoreService/", kvService)
	
	// 添加传统 HTTP 路由处理（保持兼容性）
	mux.HandleFunc("/set", handleSet(kvStore))
	mux.HandleFunc("/get", handleGet(kvStore))
	
	// 添加健康检查端点
	mux.HandleFunc("/health", handleHealth(kvService))
	mux.HandleFunc("/stats", handleStats(kvService))
	mux.HandleFunc("/keys", handleKeys(kvService))

	// 添加 CORS 中间件
	corsHandler := addCORS(mux)

	// 启动服务器
	addr := ":8765"
	fmt.Printf("KVStore server starting on %s\n", addr)
	fmt.Printf("ConnectRPC endpoint: http://localhost%s/kvstore.v1.KVStoreService/\n", addr)
	fmt.Printf("HTTP endpoints: http://localhost%s/set, http://localhost%s/get\n", addr)
	fmt.Printf("Health check: http://localhost%s/health\n", addr)
	fmt.Printf("Statistics: http://localhost%s/stats\n", addr)
	
	log.Fatal(http.ListenAndServe(
		addr,
		h2c.NewHandler(corsHandler, &http2.Server{}),
	))
}

// handleHealth 处理健康检查请求
func handleHealth(kvService *service.KVStoreService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status": "healthy", "service": "KVStore"}`))
	}
}

// handleStats 处理统计信息请求
func handleStats(kvService *service.KVStoreService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		stats := kvService.GetStats()
		
		// 格式化统计信息为JSON
		statsJSON := fmt.Sprintf(`{
			"service_stats": {
				"total_requests": %d,
				"last_request_at": "%s",
				"uptime": %d
			},
			"connection_pool": {
				"max_connections": %d,
				"active_connections": %d,
				"total_connections": %d,
				"rejected_connections": %d
			},
			"store_stats": {
				"total_keys": %d,
				"read_count": %d,
				"write_count": %d
			}
		}`,
			stats["total_requests"],
			stats["last_request_at"],
			stats["uptime"],
			stats["pool_max_connections"],
			stats["pool_active_connections"],
			stats["pool_total_connections"],
			stats["pool_rejected_connections"],
			stats["store_total_keys"],
			stats["store_read_count"],
			stats["store_write_count"])
		
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(statsJSON))
	}
}

// handleKeys 处理获取所有键的请求
func handleKeys(kvService *service.KVStoreService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		keys := kvService.GetKeys()
		
		// 构建响应结构
		response := map[string]interface{}{
			"keys":  keys,
			"count": len(keys),
		}
		
		// 序列化为JSON
		keysJSON, err := json.Marshal(response)
		if err != nil {
			http.Error(w, "Failed to marshal JSON", http.StatusInternalServerError)
			return
		}
		
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write(keysJSON)
	}
}

// handleSet 处理 Set 请求
func handleSet(kvStore *store.MemoryStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// 解析表单数据
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Failed to parse form", http.StatusBadRequest)
			return
		}

		key := r.FormValue("key")
		value := r.FormValue("value")

		if key == "" {
			http.Error(w, "Key cannot be empty", http.StatusBadRequest)
			return
		}

		// 调用存储
		err := kvStore.Set(key, value)
		if err != nil {
			http.Error(w, "Failed to set key-value pair", http.StatusInternalServerError)
			return
		}

		// 返回成功响应
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"success": true, "message": "Key-value pair set successfully"}`))
	}
}

// handleGet 处理 Get 请求
func handleGet(kvStore *store.MemoryStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// 解析表单数据
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Failed to parse form", http.StatusBadRequest)
			return
		}

		key := r.FormValue("key")

		if key == "" {
			http.Error(w, "Key cannot be empty", http.StatusBadRequest)
			return
		}

		// 调用存储
		value, found := kvStore.Get(key)

		// 返回响应
		w.Header().Set("Content-Type", "application/json")
		if found {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(fmt.Sprintf(`{"found": true, "value": "%s", "message": "Key found"}`, value)))
		} else {
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(`{"found": false, "value": "", "message": "Key not found"}`))
		}
	}
}

// addCORS 添加 CORS 头部
func addCORS(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Connect-Protocol-Version")
		
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		
		h.ServeHTTP(w, r)
	})
}
