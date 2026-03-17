package logger

import (
	"context"
	"log/slog"
)

// WithOp 返回携带最小关键字段的 logger：
// - op: 操作名（稳定事件名）
// - rid: 若 ctx 中存在 request id 则附加
// 额外字段通过 kv 传入（建议使用 user_id/task_id/article_id/url 等固定字段）。
func WithOp(ctx context.Context, op string, kv ...any) *slog.Logger {
	l := L()
	if ctx != nil {
		if rid := RequestIDFromContext(ctx); rid != "" {
			l = l.With("rid", rid)
		}
	}
	if op != "" {
		l = l.With("op", op)
	}
	if len(kv) > 0 {
		l = l.With(kv...)
	}
	return l
}

