package urlformat

import (
	"fmt"
	"net/url"
	"strings"
	"sync"
)

var (
	globalFormat Formater = &defaultFormat{}
	lock         sync.Mutex
	httpSchema   = "http://"
	httpsSchema  = "https://"
)

type Formater interface {
	FullPath(string, ...Option) string
	ObjectKey(string) string
}

func SetFormater(in Formater) {
	lock.Lock()
	defer lock.Unlock()
	globalFormat = in
}

func FullPath(image string, opts ...Option) string {
	return globalFormat.FullPath(image, opts...)
}

func ObjectKey(in string) string {
	return globalFormat.ObjectKey(in)
}

var (
	_ Formater = (*defaultFormat)(nil)
	_ Formater = (*formater)(nil)
)

type defaultFormat struct{}

func (d *defaultFormat) FullPath(in string, _ ...Option) string { return in }
func (d *defaultFormat) ObjectKey(in string) string             { return in }

type formater struct {
	domain string
}

func NewFormat(domain string) Formater {
	return &formater{
		domain: domain,
	}
}

func (f *formater) FullPath(in string, opts ...Option) string {
	o := newOptions()
	for _, opt := range opts {
		opt(o)
	}

	if !strings.HasPrefix(in, httpSchema) && !strings.HasPrefix(in, httpsSchema) && o.domain != "" {
		o.domain = strings.TrimSuffix(o.domain, "/")
		in = strings.TrimPrefix(in, "/")
		in = fmt.Sprintf("%s/%s", o.domain, in)
	}

	if o.template != "" && !strings.HasSuffix(in, o.template) {
		in = fmt.Sprintf("%s?%s", in, o.template)
	}
	return in
}

func (f *formater) ObjectKey(in string) string {
	parsed, err := url.Parse(in)
	if err != nil {
		return in
	}
	return parsed.Path
}
