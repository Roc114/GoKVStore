package service

import (
	"context"
	"sync"
	"sync/atomic"
	"time"
)

// RateLimiter 限流器
type RateLimiter struct {
	mu sync.RWMutex
	
	// 限流配置
	maxRequestsPerSecond int64
	maxBurst            int64
	
	// 当前状态
	currentTokens       int64
	lastRefillTime      time.Time
	
	// 统计信息
	totalRequests       int64
	allowedRequests     int64
	rejectedRequests    int64
	statsMutex          sync.RWMutex
}

// NewRateLimiter 创建新的限流器
func NewRateLimiter(maxRequestsPerSecond, maxBurst int64) *RateLimiter {
	if maxRequestsPerSecond <= 0 {
		maxRequestsPerSecond = 1000 // 默认每秒1000个请求
	}
	if maxBurst <= 0 {
		maxBurst = maxRequestsPerSecond // 默认突发请求数等于每秒请求数
	}
	
	return &RateLimiter{
		maxRequestsPerSecond: maxRequestsPerSecond,
		maxBurst:            maxBurst,
		currentTokens:       maxBurst,
		lastRefillTime:      time.Now(),
	}
}

// Allow 检查是否允许请求
func (rl *RateLimiter) Allow() bool {
	rl.refillTokens()
	
	// 尝试获取令牌
	if atomic.LoadInt64(&rl.currentTokens) > 0 {
		atomic.AddInt64(&rl.currentTokens, -1)
		atomic.AddInt64(&rl.allowedRequests, 1)
		atomic.AddInt64(&rl.totalRequests, 1)
		return true
	}
	
	atomic.AddInt64(&rl.rejectedRequests, 1)
	atomic.AddInt64(&rl.totalRequests, 1)
	return false
}

// AllowN 检查是否允许N个请求
func (rl *RateLimiter) AllowN(n int64) bool {
	if n <= 0 {
		return true
	}
	
	rl.refillTokens()
	
	// 尝试获取N个令牌
	if atomic.LoadInt64(&rl.currentTokens) >= n {
		atomic.AddInt64(&rl.currentTokens, -n)
		atomic.AddInt64(&rl.allowedRequests, n)
		atomic.AddInt64(&rl.totalRequests, n)
		return true
	}
	
	atomic.AddInt64(&rl.rejectedRequests, n)
	atomic.AddInt64(&rl.totalRequests, n)
	return false
}

// Wait 等待直到允许请求
func (rl *RateLimiter) Wait(ctx context.Context) error {
	for {
		if rl.Allow() {
			return nil
		}
		
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Millisecond * 10): // 10ms后重试
			continue
		}
	}
}

// WaitN 等待直到允许N个请求
func (rl *RateLimiter) WaitN(ctx context.Context, n int64) error {
	for {
		if rl.AllowN(n) {
			return nil
		}
		
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Millisecond * 10): // 10ms后重试
			continue
		}
	}
}

// refillTokens 补充令牌
func (rl *RateLimiter) refillTokens() {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	
	now := time.Now()
	elapsed := now.Sub(rl.lastRefillTime)
	
	// 计算需要补充的令牌数
	tokensToAdd := int64(elapsed.Seconds() * float64(rl.maxRequestsPerSecond))
	
	if tokensToAdd > 0 {
		// 补充令牌，但不超过最大突发数
		newTokens := atomic.LoadInt64(&rl.currentTokens) + tokensToAdd
		if newTokens > rl.maxBurst {
			newTokens = rl.maxBurst
		}
		atomic.StoreInt64(&rl.currentTokens, newTokens)
		rl.lastRefillTime = now
	}
}

// GetStats 获取限流器统计信息
func (rl *RateLimiter) GetStats() map[string]interface{} {
	rl.statsMutex.RLock()
	defer rl.statsMutex.RUnlock()
	
	return map[string]interface{}{
		"max_requests_per_second": rl.maxRequestsPerSecond,
		"max_burst":               rl.maxBurst,
		"current_tokens":          atomic.LoadInt64(&rl.currentTokens),
		"total_requests":          atomic.LoadInt64(&rl.totalRequests),
		"allowed_requests":        atomic.LoadInt64(&rl.allowedRequests),
		"rejected_requests":       atomic.LoadInt64(&rl.rejectedRequests),
		"last_refill_time":        rl.lastRefillTime.Format(time.RFC3339),
	}
}

// SetMaxRequestsPerSecond 设置每秒最大请求数
func (rl *RateLimiter) SetMaxRequestsPerSecond(max int64) {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	
	if max > 0 {
		rl.maxRequestsPerSecond = max
		// 如果新的限制更严格，可能需要调整当前令牌数
		if atomic.LoadInt64(&rl.currentTokens) > max {
			atomic.StoreInt64(&rl.currentTokens, max)
		}
	}
}

// SetMaxBurst 设置最大突发请求数
func (rl *RateLimiter) SetMaxBurst(max int64) {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	
	if max > 0 {
		rl.maxBurst = max
		// 如果新的突发限制更严格，可能需要调整当前令牌数
		if atomic.LoadInt64(&rl.currentTokens) > max {
			atomic.StoreInt64(&rl.currentTokens, max)
		}
	}
}

// Reset 重置统计信息
func (rl *RateLimiter) Reset() {
	rl.statsMutex.Lock()
	defer rl.statsMutex.Unlock()
	
	atomic.StoreInt64(&rl.totalRequests, 0)
	atomic.StoreInt64(&rl.allowedRequests, 0)
	atomic.StoreInt64(&rl.rejectedRequests, 0)
}

// GetCurrentTokens 获取当前可用令牌数
func (rl *RateLimiter) GetCurrentTokens() int64 {
	return atomic.LoadInt64(&rl.currentTokens)
}

// IsLimited 检查是否正在限流
func (rl *RateLimiter) IsLimited() bool {
	return atomic.LoadInt64(&rl.currentTokens) <= 0
}
