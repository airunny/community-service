package cache

import (
	"context"
)

type noCache struct{}

func WithNoUseCache(ctx context.Context) context.Context {
	return context.WithValue(ctx, noCache{}, struct{}{})
}

func noUseCache(ctx context.Context) bool {
	return ctx.Value(noCache{}) != nil
}
