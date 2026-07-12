package urlformat

type options struct {
	template string
	domain   string
}

func newOptions() *options {
	return &options{}
}

type Option func(o *options)

func WithTemplate(in string) Option {
	return func(o *options) {
		o.template = in
	}
}

func WithDomain(in string) Option {
	return func(o *options) {
		o.domain = in
	}
}
