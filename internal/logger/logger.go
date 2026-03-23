// Package logger log/slog をつかった構造化ログのためのパッケージ
package logger

import (
	"context"
	"log/slog"
	"os"
)

// CtxKey https://blog.cybozu.io/entry/2024/08/07/080000 こちらを参考に実装
type CtxKey string

const CtxKeyTraceID CtxKey = "trace_id"

type ContextAwareHanlder struct {
	slog.Handler
}

func (c ContextAwareHanlder) Handle(ctx context.Context, r slog.Record) error {
	keys := []CtxKey{CtxKeyTraceID}
	for _, key := range keys {
		if value := ctx.Value(key); value != nil {
			r.Add(string(key), value)
		}
	}
	return c.Handler.Handle(ctx, r)
}

func (c ContextAwareHanlder) WithAttrs(attrs []slog.Attr) slog.Handler {
	return ContextAwareHanlder{
		c.Handler.WithAttrs(attrs),
	}
}

func (c ContextAwareHanlder) WithGroup(name string) slog.Handler {
	return ContextAwareHanlder{
		c.Handler.WithGroup(name),
	}
}

// InitLogger log/slog のデフォルトのHandlerとしてContext付きのものに初期化します。
// slog.InfoContext, ErrorContextなどContextありのメソッドを呼び出すことで利用できます。
// 使用方法
// ```go
//
//	func main() {
//	    logger.InitLogger()
//	    A(context.Background())
//	}
//
//	func A(ctx context.Context) {
//	    slog.InfoContext(ctx, "A")
//	    B(ctx)
//	}
//
//	func B(ctx context.Context) {
//	    ctx = context.WithValue(ctx, CtxKeyTraceID, "some value")
//	    slog.InfoContext(ctx, "B")
//	    C(ctx)
//	}
//
//	func C(ctx context.Context) {
//	    slog.InfoContext(ctx, "C")
//	}
//
// ```
func InitLogger() {
	slog.SetDefault(
		slog.New(
			ContextAwareHanlder{
				slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
					Level: slog.LevelInfo,
				}),
			},
		),
	)
}
