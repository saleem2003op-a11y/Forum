package security

import (
	"net"
	"net/http"
	"sync"
	"time"
)

type visitor struct {
	Requests []time.Time
}

var (
	mu       sync.Mutex
	visitors = make(map[string]*visitor)
)

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}

	return host
}

func RateLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := clientIP(r)
		now := time.Now()

		mu.Lock()
		v, ok := visitors[ip]
		if !ok {
			v = &visitor{}
			visitors[ip] = v
		}

		cutoff := now.Add(-1 * time.Minute)
		filtered := v.Requests[:0]
		for _, t := range v.Requests {
			if t.After(cutoff) {
				filtered = append(filtered, t)
			}
		}
		v.Requests = filtered

		if len(v.Requests) >= 10 {
			mu.Unlock()
			http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
			return
		}

		v.Requests = append(v.Requests, now)
		mu.Unlock()

		next.ServeHTTP(w, r)
	})
}
