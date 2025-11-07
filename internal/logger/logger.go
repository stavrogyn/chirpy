package logger

import (
	"bytes"
	"log"
	"net/http"
	"os"
	"time"
)

type Logger struct {
	logger *log.Logger
}

func NewLogger() *Logger {
	return &Logger{
		logger: log.New(os.Stdout, "", log.LstdFlags),
	}
}

type loggingResponseWriter struct {
	http.ResponseWriter
	status      int
	bodyBuffer  bytes.Buffer
	maxBodySize int
}

func (lrw *loggingResponseWriter) WriteHeader(statusCode int) {
	lrw.status = statusCode
	lrw.ResponseWriter.WriteHeader(statusCode)
}

func (lrw *loggingResponseWriter) Write(body []byte) (int, error) {
	if lrw.status == 0 {
		lrw.status = http.StatusOK
	}

	if lrw.bodyBuffer.Len() < lrw.maxBodySize {
		remaining := lrw.maxBodySize - lrw.bodyBuffer.Len()
		if remaining > len(body) {
			remaining = len(body)
		}
		lrw.bodyBuffer.Write(body[:remaining])
	}

	return lrw.ResponseWriter.Write(body)
}

func (l *Logger) LoggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		l.logger.Printf("Started %s %s", r.Method, r.URL.Path)

		responseLogger := &loggingResponseWriter{
			ResponseWriter: w,
			maxBodySize:    1024, // log up to 1KB of the response body
		}

		next.ServeHTTP(responseLogger, r)

		status := responseLogger.status
		if status == 0 {
			status = http.StatusOK
		}

		responseBody := responseLogger.bodyBuffer.String()
		if responseLogger.bodyBuffer.Len() == responseLogger.maxBodySize {
			responseBody += "... (truncated)"
		}

		l.logger.Printf(
			"Completed %s %s in %s with status %d and response %q \n",
			r.Method,
			r.URL.Path,
			time.Since(start),
			status,
			responseBody,
		)
	})
}
