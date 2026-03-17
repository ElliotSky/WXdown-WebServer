package logger

import (
	"context"
	"crypto/rand"
	"encoding/hex"
)

type ctxKey string

const (
	ctxKeyRequestID ctxKey = "request_id"
	HeaderRequestID        = "X-Request-ID"
)

func NewRequestID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		// fallback：极小概率走到这里，返回短一些也无所谓
		return "rid-unknown"
	}
	return hex.EncodeToString(b[:])
}

func WithRequestID(ctx context.Context, rid string) context.Context {
	return context.WithValue(ctx, ctxKeyRequestID, rid)
}

func RequestIDFromContext(ctx context.Context) string {
	v := ctx.Value(ctxKeyRequestID)
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

