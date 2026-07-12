package icontext

import (
	"context"
	"os"

	"git.kuainiujinke.com/ma/channel-service/pkg/env" // nolint
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/metadata"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel/trace"
)

const (
	ClientIP                 = "x-md-global-real-ip"                 // client iP
	LanguageCodeKey          = "x-md-global-language-code"           // language code
	CountryCodeKey           = "x-md-global-country-code"            // country code
	PreferredLanguageCodeKey = "x-md-global-preferred-language-code" // preferred language code
	UserIDKey                = "x-md-global-user-id"                 // user id
	PlatformKey              = "x-md-global-platform"                // platform
	ChannelKey               = "x-md-global-channel"                 // channel
	RequestIDKey             = "x-md-global-request-id"              // request id
	AdminReginNameKey        = "x-md-global-admin-region"            // admin region
	AdminEnglishUserNameKey  = "x-md-global-admin-english-user-name" // admin en user name
	AdminChineseUserNameKey  = "x-md-global-admin-chinese-user-name" // admin cn user name
	AdminUserEmailKey        = "x-md-global-admin-user-email"        // admin user email
	AdminUserIDKey           = "x-md-global-admin-user-id"           // admin user id
)

func withValue(ctx context.Context, key, value string) context.Context {
	md, ok := metadata.FromServerContext(ctx)
	if !ok {
		md = metadata.Metadata{}
	}
	md.Set(key, value)
	return metadata.NewServerContext(ctx, md)
}

func fromValue(ctx context.Context, key string) (string, bool) {
	md, ok := metadata.FromServerContext(ctx)
	if !ok {
		return "", false
	}

	out := md.Get(key)
	return out, out != ""
}

func WithPlatform(ctx context.Context, in env.Platform) context.Context {
	return withValue(ctx, PlatformKey, string(in))
}

func PlatformFrom(ctx context.Context) (env.Platform, bool) {
	plat, ok := fromValue(ctx, PlatformKey)
	return env.Platform(plat), ok
}

func WithClientIP(ctx context.Context, in string) context.Context {
	return withValue(ctx, ClientIP, in)
}

func ClientIPFrom(ctx context.Context) (string, bool) {
	return fromValue(ctx, ClientIP)
}

func WithUserID(ctx context.Context, in string) context.Context {
	return withValue(ctx, UserIDKey, in)
}

func UserIDFrom(ctx context.Context) (string, bool) {
	return fromValue(ctx, UserIDKey)
}

func WithLanguageCode(ctx context.Context, in string) context.Context {
	return withValue(ctx, LanguageCodeKey, in)
}

func LanguageCodeFrom(ctx context.Context) (string, bool) {
	return fromValue(ctx, LanguageCodeKey)
}

func WithPreferredLanguageCode(ctx context.Context, in string) context.Context {
	return withValue(ctx, PreferredLanguageCodeKey, in)
}

func PreferredLanguageCodeFrom(ctx context.Context) (string, bool) {
	return fromValue(ctx, PreferredLanguageCodeKey)
}

func WithCountryCode(ctx context.Context, in string) context.Context {
	return withValue(ctx, CountryCodeKey, in)
}

func CountryCodeFrom(ctx context.Context) (string, bool) {
	return fromValue(ctx, CountryCodeKey)
}

func WithChannel(ctx context.Context, in string) context.Context {
	return withValue(ctx, ChannelKey, in)
}

func ChannelFrom(ctx context.Context) (string, bool) {
	return fromValue(ctx, ChannelKey)
}

func WithRequestID(ctx context.Context, in string) context.Context {
	return withValue(ctx, RequestIDKey, in)
}

func RequestIDFrom(ctx context.Context) (string, bool) {
	return fromValue(ctx, RequestIDKey)
}

func WithAdminRegin(ctx context.Context, in string) context.Context {
	return withValue(ctx, AdminReginNameKey, in)
}

func AdminReginFrom(ctx context.Context) (string, bool) {
	return fromValue(ctx, AdminReginNameKey)
}

func WithAdminEnglishUserName(ctx context.Context, in string) context.Context {
	return withValue(ctx, AdminEnglishUserNameKey, in)
}

func AdminEnglishUserNameFrom(ctx context.Context) (string, bool) {
	return fromValue(ctx, AdminEnglishUserNameKey)
}

func WithAdminChineseUserName(ctx context.Context, in string) context.Context {
	return withValue(ctx, AdminChineseUserNameKey, in)
}

func AdminChineseUserNameFrom(ctx context.Context) (string, bool) {
	return fromValue(ctx, AdminChineseUserNameKey)
}

func WithAdminUserEmail(ctx context.Context, in string) context.Context {
	return withValue(ctx, AdminUserEmailKey, in)
}

func AdminUserEmailFrom(ctx context.Context) (string, bool) {
	return fromValue(ctx, AdminUserEmailKey)
}

func WithAdminUserID(ctx context.Context, in string) context.Context {
	return withValue(ctx, AdminUserIDKey, in)
}

func AdminUserIDFrom(ctx context.Context) (string, bool) {
	return fromValue(ctx, AdminUserIDKey)
}

func NewRequestIDContext() context.Context {
	requestID := uuid.NewString()
	return WithRequestID(context.Background(), requestID)
}

func LoggerValues() []interface{} {
	return []interface{}{
		"platform", log.Valuer(func(ctx context.Context) interface{} {
			platform, _ := PlatformFrom(ctx)
			return platform
		}),
		"user_id", log.Valuer(func(ctx context.Context) interface{} {
			userID, _ := UserIDFrom(ctx)
			return userID
		}),
		"language_code", log.Valuer(func(ctx context.Context) interface{} {
			langCode, _ := LanguageCodeFrom(ctx)
			return langCode
		}),
		"country_code", log.Valuer(func(ctx context.Context) interface{} {
			countryCode, _ := CountryCodeFrom(ctx)
			return countryCode
		}),
		"preferred_language_code", log.Valuer(func(ctx context.Context) interface{} {
			preferredLanguageCode, _ := PreferredLanguageCodeFrom(ctx)
			return preferredLanguageCode
		}),
		"client_ip", log.Valuer(func(ctx context.Context) interface{} {
			clientIP, _ := ClientIPFrom(ctx)
			return clientIP
		}),
		"channel", log.Valuer(func(ctx context.Context) any {
			channel, _ := ChannelFrom(ctx)
			return channel
		}),
		"admin_user_id", log.Valuer(func(ctx context.Context) any {
			value, _ := AdminUserIDFrom(ctx)
			return value
		}),
		"admin_user_email", log.Valuer(func(ctx context.Context) any {
			value, _ := AdminUserEmailFrom(ctx)
			return value
		}),
		"request_id", log.Valuer(func(ctx context.Context) any {
			if span := trace.SpanContextFromContext(ctx); span.HasTraceID() {
				return span.TraceID().String()
			}
			requestID, _ := RequestIDFrom(ctx)
			return requestID
		}),
		"namespace", log.Valuer(func(_ context.Context) interface{} {
			return os.Getenv("NAMESPACE")
		}),
	}
}
