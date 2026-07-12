package middleware

import (
	"context"
)

type TokenResult struct {
	UserID string `json:"user_id"`
}

type ParseToken interface {
	Parse(context.Context, string) (*TokenResult, error)
}

type CustomReply interface {
	Body() []byte
	ContentType() string
}

type options struct {
	parseToken ParseToken
}

type Option func(options *options)

func WithParseToken(in ParseToken) Option {
	return func(o *options) {
		o.parseToken = in
	}
}
