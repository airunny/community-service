package i18n

type options struct {
	languageCode    string
	defaultLanguage string
}

func defaultOptions() *options {
	return &options{
		defaultLanguage: defaultLanguage,
	}
}

type Option func(*options)

func WithLanguage(in string) Option {
	return func(o *options) {
		o.languageCode = in
	}
}

func WithDefaultLanguage(in string) Option {
	return func(o *options) {
		o.defaultLanguage = in
	}
}
