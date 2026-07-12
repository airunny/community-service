package code

type TimeLayout string

const (
	TimeLayoutDay  TimeLayout = "20060102"
	TimeLayoutHour TimeLayout = "2006010215"
	TimeLayoutMin  TimeLayout = "200601021504"
	TimeLayoutSec  TimeLayout = "20060102150405"
)

type options struct {
	layout  TimeLayout
	channel string
}

func defaultOptions() *options {
	return &options{
		layout: TimeLayoutDay,
	}
}

type Option func(*options)

func WithTimeLayout(layout TimeLayout) Option {
	return func(o *options) {
		o.layout = layout
	}
}

func WithChannel(in string) Option {
	return func(o *options) {
		o.channel = in
	}
}
