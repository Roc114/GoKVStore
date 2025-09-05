package service

import (
	"context"
	"connectrpc.com/connect"
	"encoding/json"
	"net/http"
)

// KVStoreServiceHandler 实现 ConnectRPC 的 HTTP 处理器接口
type KVStoreServiceHandler struct {
	service *KVStoreService
}

// NewKVStoreServiceHandler 创建新的处理器
func NewKVStoreServiceHandler(service *KVStoreService) *KVStoreServiceHandler {
	return &KVStoreServiceHandler{service: service}
}

// ServeHTTP 实现 http.Handler 接口
func (h *KVStoreServiceHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// 设置 CORS 头部
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Connect-Protocol-Version")
	
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}
	
	// 根据路径分发到不同的处理方法
	switch r.URL.Path {
	case "/kvstore.v1.KVStoreService/Set":
		h.handleSet(w, r)
	case "/kvstore.v1.KVStoreService/Get":
		h.handleGet(w, r)
	default:
		http.NotFound(w, r)
	}
}

// handleSet 处理 Set 请求
func (h *KVStoreServiceHandler) handleSet(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	// 解析 JSON 请求体
	var req SetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	
	// 调用服务
	ctx := context.Background()
	connectReq := &connect.Request[SetRequest]{
		Msg: &req,
	}
	
	resp, err := h.service.Set(ctx, connectReq)
	if err != nil {
		// 处理 ConnectRPC 错误
		if connectErr, ok := err.(*connect.Error); ok {
			http.Error(w, connectErr.Message(), int(connectErr.Code()))
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	
	// 返回响应
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp.Msg)
}

// handleGet 处理 Get 请求
func (h *KVStoreServiceHandler) handleGet(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	// 解析 JSON 请求体
	var req GetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	
	// 调用服务
	ctx := context.Background()
	connectReq := &connect.Request[GetRequest]{
		Msg: &req,
	}
	
	resp, err := h.service.Get(ctx, connectReq)
	if err != nil {
		// 处理 ConnectRPC 错误
		if connectErr, ok := err.(*connect.Error); ok {
			http.Error(w, connectErr.Message(), int(connectErr.Code()))
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	
	// 返回响应
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp.Msg)
}

// 让 KVStoreService 实现 http.Handler 接口
func (s *KVStoreService) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	handler := NewKVStoreServiceHandler(s)
	handler.ServeHTTP(w, r)
}
