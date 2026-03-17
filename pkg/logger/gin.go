package logger

import (
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"log/slog"
)

// RequestIDMiddleware 注入/回传请求ID，便于链路追踪。
func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		rid := c.GetHeader(HeaderRequestID)
		if rid == "" {
			rid = NewRequestID()
		}
		c.Writer.Header().Set(HeaderRequestID, rid)
		c.Request = c.Request.WithContext(WithRequestID(c.Request.Context(), rid))
		c.Next()
	}
}

// AccessLogMiddleware 最小关键访问日志：
// - 5xx: error
// - 4xx: warn
// - 慢请求: warn
// - 其他: debug（在 release 里通常不会输出）
func AccessLogMiddleware(slowThreshold time.Duration) gin.HandlerFunc {
	if slowThreshold <= 0 {
		slowThreshold = 1200 * time.Millisecond
	}
	return func(c *gin.Context) {
		start := time.Now()
		path := sanitizeURLForLog(c.Request.URL)
		method := c.Request.Method
		clientIP := c.ClientIP()

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()

		rid := RequestIDFromContext(c.Request.Context())
		l := L()
		if rid != "" {
			l = l.With(slog.String("rid", rid))
		}

		attrs := []any{
			"ip", clientIP,
			"method", method,
			"path", path,
			"status", status,
			"latency_ms", latency.Milliseconds(),
		}
		if es := c.Errors.String(); es != "" {
			attrs = append(attrs, "errors", es)
		}

		switch {
		case status >= 500:
			l.Error("http", attrs...)
		case status >= 400:
			l.Warn("http", attrs...)
		case latency >= slowThreshold:
			l.Warn("http_slow", attrs...)
		default:
			l.Debug("http", attrs...)
		}
	}
}

func sanitizeURLForLog(u *url.URL) string {
	if u == nil {
		return ""
	}
	if u.RawQuery == "" {
		return u.Path
	}

	q := u.Query()
	if len(q) == 0 {
		return u.Path
	}

	redact := func(key string) bool {
		k := strings.ToLower(strings.TrimSpace(key))
		if k == "" {
			return false
		}
		// 明确高风险字段 + 通用 token 匹配
		if k == "token" || k == "access_token" || k == "refresh_token" || k == "id_token" {
			return true
		}
		if k == "password" || k == "passwd" || k == "pass" {
			return true
		}
		if k == "authorization" || k == "auth" {
			return true
		}
		return strings.Contains(k, "token") || strings.Contains(k, "secret") || strings.Contains(k, "signature") || strings.Contains(k, "sig")
	}

	// 对敏感参数做值脱敏；非敏感保持原样
	for key, vals := range q {
		if !redact(key) {
			continue
		}
		if len(vals) == 0 {
			q.Del(key)
			continue
		}
		q[key] = []string{"[REDACTED]"}
	}

	enc := q.Encode()
	if enc == "" {
		return u.Path
	}

	// 防止极端长 query 打爆日志（保留前 512 字符）
	const maxLen = 512
	if len(enc) > maxLen {
		enc = enc[:maxLen] + "...(truncated)"
	}
	return u.Path + "?" + enc
}

