// requestlog/requestlog.go//go:build !solution

package requestlog

import (
	"net/http"
	"strconv"
	"sync/atomic"
	"time"

	"go.uber.org/zap"
)

var reqCounter uint64

func nextRequestID() string {
	id := atomic.AddUint64(&reqCounter, 1)
	return strconv.FormatUint(id, 10)
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusRecorder) Write(b []byte) (int, error) {
	if s.status == 0 {
		s.status = http.StatusOK
	}
	return s.ResponseWriter.Write(b)
}

func Log(l *zap.Logger) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			reqID := nextRequestID()
			path := r.URL.Path
			method := r.Method
			start := time.Now()

			l.Info("request started",
				zap.String("path", path),
				zap.String("method", method),
				zap.String("request_id", reqID),
			)

			rec := &statusRecorder{ResponseWriter: w}

			defer func() {
				duration := time.Since(start)
				statusCode := rec.status
				if statusCode == 0 {
					statusCode = http.StatusOK
				}

				if recov := recover(); recov != nil {
					l.Info("request panicked",
						zap.String("path", path),
						zap.String("method", method),
						zap.String("request_id", reqID),
						zap.Duration("duration", duration),
						zap.Int("status_code", statusCode),
					)
					panic(recov)
				} else {
					l.Info("request finished",
						zap.String("path", path),
						zap.String("method", method),
						zap.String("request_id", reqID),
						zap.Duration("duration", duration),
						zap.Int("status_code", statusCode),
					)
				}
			}()

			next.ServeHTTP(rec, r)
		})
	}
}
