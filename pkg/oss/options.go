package oss

import (
	"github.com/aliyun/aliyun-oss-go-sdk/oss"
	"github.com/google/uuid"
)

type options struct {
	fileName string
	callOpts []oss.Option
	ext      string
}

func newOptions() *options {
	return &options{
		fileName: uuid.NewString(),
	}
}

type Option func(*options)

func WithFileName(in string) Option {
	return func(o *options) {
		o.fileName = in
	}
}

func WithContentType(in string) Option {
	return func(o *options) {
		o.callOpts = append(o.callOpts, oss.ContentType(in))
	}
}

func WithCallOptions(callOpts ...oss.Option) Option {
	return func(o *options) {
		o.callOpts = callOpts
	}
}

func WithExt(in string) Option {
	return func(o *options) {
		o.ext = in
	}
}
