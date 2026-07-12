package upstream

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/go-resty/resty/v2"
	semconv "go.opentelemetry.io/otel/semconv/v1.4.0"
	"go.opentelemetry.io/otel/trace"
)

type Config struct {
	SMSDomain           string            `json:"sms_domain"`
	RightsDomain        string            `json:"rights_domain"`
	PushDomain          string            `json:"push_domain"`
	PhilDomain          string            `json:"phil_domain"`
	EncryptorDomain     string            `json:"encryptor_domain"`
	PakistanDomain      string            `json:"pakistan_domain"`
	IndonesiaDomain     string            `json:"indonesia_domain"`
	MaDomain            string            `json:"ma_domain"` // Base URL for MA external APIs (e.g. /external/sources/{sourceCode})
	TelemarketingDomain string            `json:"telemarketing_domain"`
	MaManagerDomain     string            `json:"ma_manager_domain"`
	TurboDomain         string            `json:"turbo_domain"`
	ChinaDomains        map[string]string `json:"china_domains"`
}

type Upstream struct {
	httpClient          *resty.Client
	smsDomain           string
	rightsDomain        string
	pushDomain          string
	philDomain          string
	encryptorDomain     string
	pakistanDomain      string
	indonesiaDomain     string
	chinaDomains        map[string]string
	maDomain            string
	telemarketingDomain string
	maManagerDomain     string
	turboDomain         string
}

func NewUpstream(c *Config) (*Upstream, error) {
	if c == nil {
		return nil, fmt.Errorf("upstream config is nil")
	}

	if c.SMSDomain == "" {
		return nil, fmt.Errorf("upstream config sms_domain is empty")
	}

	if c.RightsDomain == "" {
		return nil, fmt.Errorf("upstream config rights_domain is empty")
	}

	if c.PushDomain == "" {
		return nil, fmt.Errorf("upstream config push_domain is empty")
	}

	tracer := NewTracer()
	return &Upstream{
		httpClient: resty.New().
			SetTimeout(50 * time.Second).
			OnBeforeRequest(BeforeRequestWrap(tracer)).
			OnAfterResponse(AfterResponse(tracer)),
		smsDomain:           c.SMSDomain,
		rightsDomain:        c.RightsDomain,
		pushDomain:          c.PushDomain,
		philDomain:          c.PhilDomain,
		encryptorDomain:     c.EncryptorDomain,
		pakistanDomain:      c.PakistanDomain,
		indonesiaDomain:     c.IndonesiaDomain,
		chinaDomains:        c.ChinaDomains,
		maDomain:            c.MaDomain,
		telemarketingDomain: c.TelemarketingDomain,
		maManagerDomain:     c.MaManagerDomain,
		turboDomain:         c.TurboDomain,
	}, nil
}

func BeforeRequestWrap(tracer *Tracer) resty.RequestMiddleware {
	return func(_ *resty.Client, req *resty.Request) error {
		var (
			span trace.Span
			ctx  = req.Context()
		)
		operation, _ := ctx.Value(routeKey{}).(string)
		if operation == "" {
			operation = req.URL
		}
		ctx, span = tracer.Start(ctx, operation, headerCarrier(req.Header))
		setClientSpan(ctx, span, req)
		ctx = context.WithValue(ctx, spanKey{}, span)
		req.SetContext(ctx)

		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")
		return nil
	}
}

func AfterResponse(tracer *Tracer) resty.ResponseMiddleware {
	return func(_ *resty.Client, response *resty.Response) (err error) {
		var (
			span trace.Span
			req  = response.Request
			ctx  = req.Context()
		)

		span, ok := ctx.Value(spanKey{}).(trace.Span)
		if !ok {
			ctx, span = tracer.Start(ctx, req.URL, headerCarrier(req.Header))
			setClientSpan(ctx, span, req)
		}
		span.SetAttributes(semconv.HTTPTargetKey.String(response.Request.RawRequest.URL.Path))
		defer func() {
			tracer.End(ctx, span, response.StatusCode(), err)
		}()

		if response.StatusCode() != http.StatusOK {
			err = fmt.Errorf("response code got %d expected 200", response.StatusCode())
			return err
		}

		ret := response.Result()
		if check, ok := ret.(CheckResponse); ok {
			err = check.Error()
		}
		return
	}
}
