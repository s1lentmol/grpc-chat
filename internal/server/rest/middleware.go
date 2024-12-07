package rest

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/s1lentmol/grpc-chat/pkg/logger"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// responseWriter wraps http.ResponseWriter to capture status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
	written    int64
}

func newResponseWriter(w http.ResponseWriter) *responseWriter {
	return &responseWriter{
		ResponseWriter: w,
		statusCode:     http.StatusOK,
	}
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	n, err := rw.ResponseWriter.Write(b)
	rw.written += int64(n)
	return n, err
}

func (s *Server) logMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		requestID := uuid.New().String()

		clientIP := getClientIP(r)
		endpoint := r.URL.Path
		httpMethod := r.Method

		requestBody, err := getRequestBody(r)
		if err != nil {
			logger.Error("Failed to read request body",
				zap.Error(err),
				zap.String("request_id", requestID),
				zap.String("endpoint", endpoint),
			)
			s.respondWithError(w, http.StatusInternalServerError, ErrMsgInternalServerError)
			return
		}

		logger.Info("Incoming request",
			zap.String("request_id", requestID),
			zap.String("client_ip", clientIP),
			zap.String("method", httpMethod),
			zap.String("endpoint", endpoint),
			zap.String("request_body", requestBody),
		)

		// Add request ID to context
		ctx := context.WithValue(r.Context(), contextKeyReqID, requestID)
		r = r.WithContext(ctx)

		// Wrap response writer to capture status code
		rw := newResponseWriter(w)

		// Serve the request
		next.ServeHTTP(rw, r)

		// Log response
		duration := time.Since(start)
		logger.Info("Request completed",
			zap.String("request_id", requestID),
			zap.String("method", httpMethod),
			zap.String("endpoint", endpoint),
			zap.Int("status_code", rw.statusCode),
			zap.Duration("duration", duration),
			zap.Int64("response_size", rw.written),
		)
	})
}

func getClientIP(r *http.Request) string {
	ip := r.Header.Get("X-Forwarded-For")
	if ip == "" {
		ip = r.RemoteAddr
	}

	colonIndex := strings.Index(ip, ":")
	if colonIndex != -1 {
		ip = ip[:colonIndex]
	}
	return ip
}

func getRequestBody(r *http.Request) (string, error) {
	requestBodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		return "", err
	}

	r.Body = io.NopCloser(bytes.NewBuffer(requestBodyBytes))

	var requestBody any
	if err := json.Unmarshal(requestBodyBytes, &requestBody); err != nil {
		return "", err
	}

	requestBodyJSON, err := json.MarshalIndent(requestBody, "", "  ")
	if err != nil {
		return "", err
	}

	return string(requestBodyJSON), nil
}
