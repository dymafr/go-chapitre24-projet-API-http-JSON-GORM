package main

import (
	"net/http"
	"sync/atomic"
	"time"
)

type metricsCounter struct {
	Total uint64 `json:"total"`
}

func (m *metricsCounter) Inc() {
	atomic.AddUint64(&m.Total, 1)
}

func (m *metricsCounter) Value() uint64 {
	return atomic.LoadUint64(&m.Total)
}

var globalMetrics metricsCounter

func logMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		logger.Info("[REQ]", "method", r.Method, "path", r.URL.Path)
		next.ServeHTTP(w, r)
		logger.Info("[DONE]", "method", r.Method, "path", r.URL.Path, "duration", time.Since(start))

	})
}

func recoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				logger.Error("[PANIC]", "err", rec)
				http.Error(w, "Erreur interne du serveur", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func metricsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		globalMetrics.Inc()
		next.ServeHTTP(w, r)
	})
}

func applyMiddlewares(h http.Handler, mws ...func(http.Handler) http.Handler) http.Handler {
	for _, mw := range mws {
		h = mw(h)
	}
	return h
}
