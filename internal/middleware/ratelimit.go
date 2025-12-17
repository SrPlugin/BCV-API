package middleware

import (
	"fmt"
	"net/http"
	"sync"
	"time"

	"bcv-api/internal/config"

	"golang.org/x/time/rate"
)

type rateLimiter struct {
	clients map[string]*clientLimiter
	mu      sync.RWMutex
	rate    rate.Limit
	burst   int
}

type clientLimiter struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

const (
	cleanupInterval = 5 * time.Minute
	maxClients      = 10000
)

var (
	globalLimiter *rateLimiter
	once          sync.Once
	globalConfig  *config.Config
)

func InitRateLimiter(cfg *config.Config) {
	globalConfig = cfg
	once.Do(func() {
		globalLimiter = &rateLimiter{
			clients: make(map[string]*clientLimiter),
			rate:    rate.Every(time.Minute / time.Duration(cfg.RateLimitPerMin)),
			burst:   cfg.RateLimitPerMin,
		}

		go globalLimiter.cleanup()
	})
}

func initRateLimiter() {
	if globalConfig == nil {
		cfg := config.Load()
		InitRateLimiter(cfg)
		return
	}
	InitRateLimiter(globalConfig)
}

func getClientLimiter(ip string) *rate.Limiter {
	once.Do(initRateLimiter)

	globalLimiter.mu.Lock()
	defer globalLimiter.mu.Unlock()

	client, exists := globalLimiter.clients[ip]
	if !exists {
		if len(globalLimiter.clients) >= maxClients {
			return nil
		}
		limiter := rate.NewLimiter(globalLimiter.rate, globalLimiter.burst)
		client = &clientLimiter{
			limiter:  limiter,
			lastSeen: time.Now(),
		}
		globalLimiter.clients[ip] = client
	} else {
		client.lastSeen = time.Now()
	}

	return client.limiter
}

func (rl *rateLimiter) cleanup() {
	ticker := time.NewTicker(cleanupInterval)
	defer ticker.Stop()

	for range ticker.C {
		rl.mu.Lock()
		for ip, client := range rl.clients {
			if time.Since(client.lastSeen) > 10*time.Minute {
				delete(rl.clients, ip)
			}
		}
		rl.mu.Unlock()
	}
}

func getIP(r *http.Request) string {
	ip := r.Header.Get("X-Forwarded-For")
	if ip != "" {
		return ip
	}
	ip = r.Header.Get("X-Real-IP")
	if ip != "" {
		return ip
	}
	return r.RemoteAddr
}

func RateLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := getIP(r)
		limiter := getClientLimiter(ip)

		if limiter == nil {
			http.Error(w, "Too many clients", http.StatusServiceUnavailable)
			return
		}

		limit := 60
		if globalConfig != nil {
			limit = globalConfig.RateLimitPerMin
		}

		if !limiter.Allow() {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", limit))
			w.Header().Set("X-RateLimit-Remaining", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			w.Write([]byte(fmt.Sprintf(`{"success":false,"error":"Rate limit exceeded. Maximum %d requests per minute."}`, limit)))
			return
		}

		remaining := int(limiter.Burst()) - int(limiter.Tokens())
		if remaining < 0 {
			remaining = 0
		}
		w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", limit))
		w.Header().Set("X-RateLimit-Remaining", fmt.Sprintf("%d", remaining))

		next.ServeHTTP(w, r)
	})
}
