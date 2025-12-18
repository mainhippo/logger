package logger

import "context"

func TraceCtx(ctx context.Context, msg string) { getDefault().TraceCtx(ctx, msg) }
func DebugCtx(ctx context.Context, msg string) { getDefault().DebugCtx(ctx, msg) }
func InfoCtx(ctx context.Context, msg string)  { getDefault().InfoCtx(ctx, msg) }
func WarnCtx(ctx context.Context, msg string)  { getDefault().WarnCtx(ctx, msg) }
func ErrorCtx(ctx context.Context, msg string) { getDefault().ErrorCtx(ctx, msg) }
func FatalCtx(ctx context.Context, msg string) { getDefault().FatalCtx(ctx, msg) }
