package handlers

import (
	"net/http"
)

func AccessHandle(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if r.URL.Path == "/static/" {
            http.Error(w, "Page Not Found", http.StatusNotFound)
            return
        }
        
        next.ServeHTTP(w, r)
    })
}