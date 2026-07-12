package upstream

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/go-kratos/kratos/v2/log"
)

var (
	crowedEventHeaders = map[string]string{
		"X-User-Session": "eyJpZCI6MSwidXNlcklkIjoic2h1eWluIiwidXNlcm5hbWUiOiLlsI/pvpnlpbMxIiwiZW1haWwiOiJ4aWFvbG9uZ252QGt1YWluaXVncm91cC5jb20iLCJjcmVhdGVkQXQiOiIwMDAxLTAxLTAxVDAwOjAwOjAwWiIsImxhc3RBY2Nlc3MiOiIwMDAxLTAxLTAxVDAwOjAwOjAwWiIsImlwQWRkcmVzcyI6IiIsInVzZXJBZ2VudCI6IiJ9",
		"Authorization":  "Bearer channel",
	}
	turboAuthSchema = "Bearer"
)

func (c *Upstream) ReachTemplate(ctx context.Context, in *ReachTemplateRequest) (*ReachTemplateReply, error) {
	in.SetSign()
	var out ReachTemplateReply
	_, err := c.httpClient.R().
		SetContext(WithRoute(ctx, "/templateNew/search")).
		SetBody(in).
		SetResult(&out).
		Post(fmt.Sprintf("%s/templateNew/search", c.smsDomain))
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Upstream) Reach(ctx context.Context, in *ReachRequest) (*ReachReply, string, error) {
	var (
		out  ReachReply
		body string
	)
	// IVR与其他触达不共用接口
	if in.Type == ReachTypeIVR {
		return c.ReachIVR(ctx, in)
	}

	res, err := c.httpClient.R().
		SetContext(WithRoute(ctx, "/smsSafe/templateSend")).
		SetBody(in).
		SetResult(&out).
		Post(fmt.Sprintf("%s/smsSafe/templateSend", c.smsDomain))
	if res != nil {
		body = string(res.Body())
	}

	if err != nil {
		return nil, body, err
	}
	return &out, body, nil
}

func (c *Upstream) ReachIVR(ctx context.Context, in *ReachRequest) (*ReachReply, string, error) {
	var (
		out  ReachReply
		body string
	)

	ivrJob := IVRJob{
		SafeMobile: in.SafeMobile,
		Args:       in.TemplateParams,
		ExtendInfo: map[string]interface{}{
			"user_uuid": in.UserUUID,
		},
	}
	jobs := []IVRJob{ivrJob}
	reachReq := IVRReachRequest{
		AppCode:      in.AppCode,
		TemplateName: in.TemplateName,
		MerchantKey:  in.MerchantKey,
		Jobs:         jobs,
	}

	res, err := c.httpClient.R().
		SetContext(WithRoute(ctx, "/ivr/templateSend")).
		SetBody(reachReq).
		SetResult(&out).
		Post(fmt.Sprintf("%s/ivr/templateSend", c.smsDomain))
	if res != nil {
		body = string(res.Body())
	}

	if err != nil {
		return nil, body, err
	}
	out.Data.RequestID = out.Data.SmsVoiceKey
	return &out, body, nil
}

func (c *Upstream) MexicoPushSend(ctx context.Context, in *MexicoPushSendRequest) (*MexicoPushSendReply, string, error) {
	var (
		out  MexicoPushSendReply
		body string
	)

	res, err := c.httpClient.R().
		SetContext(WithRoute(ctx, "/mx/hubble/fcm/push")).
		SetBody(in).
		SetResult(&out).
		Post(fmt.Sprintf("%s/mx/hubble/fcm/push", c.pushDomain))
	if res != nil {
		body = string(res.Body())
	}

	if err != nil {
		return nil, body, err
	}
	return &out, body, nil
}

func (c *Upstream) PushSend(ctx context.Context, in *PushSendRequest) (*PushSendReply, string, error) {
	var (
		out  PushSendReply
		body string
	)

	res, err := c.httpClient.R().
		SetContext(WithRoute(ctx, "/appPush/send")).
		SetBody(in).
		SetResult(&out).
		Post(fmt.Sprintf("%s/appPush/send", c.smsDomain))
	if res != nil {
		body = string(res.Body())
	}

	if err != nil {
		return nil, body, err
	}
	return &out, body, nil
}

func (c *Upstream) DistributeRights(ctx context.Context, in *DistributeRightsRequest) (*DistributeRightsReply, string, error) {
	var (
		out  DistributeRightsReply
		body string
	)

	res, err := c.httpClient.R().
		SetContext(WithRoute(ctx, "/v1/distribute/coupon")).
		SetBody(in).
		SetResult(&out).
		Post(fmt.Sprintf("%s/v1/distribute/coupon", c.rightsDomain))
	if res != nil {
		body = string(res.Body())
	}

	if err != nil {
		return nil, body, err
	}
	return &out, body, nil
}

func (c *Upstream) DistributeRightsPack(ctx context.Context, in *DistributeRightsPackRequest) (*DistributeRightsPackReply, string, error) {
	var (
		out  DistributeRightsPackReply
		body string
	)

	res, err := c.httpClient.R().
		SetContext(WithRoute(ctx, "/v1/distribute/rightsPack")).
		SetBody(in).
		SetResult(&out).
		Post(fmt.Sprintf("%s/v1/distribute/rightsPack", c.rightsDomain))
	if res != nil {
		body = string(res.Body())
	}

	if err != nil {
		return nil, body, err
	}
	return &out, body, nil
}

func (c *Upstream) Callback(ctx context.Context, in *CallbackRequest) (bool, string, error) {
	var (
		out  CallbackReply
		body string
	)

	res, err := c.httpClient.R().
		SetContext(WithRoute(ctx, in.CallbackURL)).
		SetBody(in.Body).
		SetResult(&out).
		Post(in.CallbackURL)
	if res != nil {
		body = string(res.Body())
	}
	if err != nil {
		return false, body, err
	}
	return true, body, nil
}

func (c *Upstream) GetPhilippine(ctx context.Context, in *GetPhilippineUserRequest) (*GetPhilippineUserReply, string, error) {
	var (
		out  GetPhilippineUserReply
		body string
	)

	res, err := c.httpClient.R().
		SetContext(WithRoute(ctx, "/v1/individual/GetUserInfoByUserUuid")).
		SetBody(in).
		SetResult(&out).
		Post(fmt.Sprintf("%s/v1/individual/GetUserInfoByUserUuid", c.philDomain))
	if res != nil {
		body = string(res.Body())
	}

	if err != nil {
		return nil, body, err
	}
	return &out, body, nil
}

func (c *Upstream) DecryptPlain(ctx context.Context, in []*DecryptPlainHash) (map[string]string, string, error) {
	if len(in) == 0 {
		return nil, "", fmt.Errorf("decrypt hashes is empty")
	}
	domain := c.smsDomain
	if c.encryptorDomain != "" {
		domain = c.encryptorDomain
	}
	route := "/decrypt/plain/"

	var (
		out  DecryptPlainReply
		body string
	)

	res, err := c.httpClient.R().
		SetContext(WithRoute(ctx, route)).
		SetBody(in).
		SetResult(&out).
		Post(fmt.Sprintf("%s%s", domain, route))
	if res != nil {
		body = string(res.Body())
	}
	if err != nil {
		return nil, body, err
	}
	if out.Code != 0 {
		return nil, body, out.Error()
	}
	if out.Data == nil {
		return nil, body, fmt.Errorf("decrypt response data is empty")
	}
	return out.Data, body, nil
}

func (c *Upstream) GetPakistan(ctx context.Context, in *GetPakistanUserRequest) (*GetPakistanUserReply, string, error) {
	var (
		out  GetPakistanUserReply
		body string
	)

	res, err := c.httpClient.R().
		SetContext(WithRoute(ctx, "/v1/biz/getUserInfo")).
		SetBody(in).
		SetResult(&out).
		Post(fmt.Sprintf("%s/v1/biz/getUserInfo", c.pakistanDomain))
	if res != nil {
		body = string(res.Body())
	}

	if err != nil {
		return nil, body, err
	}
	return &out, body, nil
}

func (c *Upstream) GetIndonesia(ctx context.Context, in *GetIndonesiaUserRequest) (*GetIndonesiaUserReply, string, error) {
	var (
		out  GetIndonesiaUserReply
		body string
	)

	res, err := c.httpClient.R().
		SetContext(WithRoute(ctx, "/v1/biz/asset/getUserInfo")).
		SetBody(in).
		SetResult(&out).
		Post(fmt.Sprintf("%s/v1/biz/asset/getUserInfo", c.indonesiaDomain))
	if res != nil {
		body = string(res.Body())
	}

	if err != nil {
		return nil, body, err
	}
	return &out, body, nil
}

// GetMaUserSource calls GET /external/sources/{sourceCode} (no auth).
// Only ACTIVE sources are returned; DISABLED is reported as not found by the remote API.
func (c *Upstream) GetMaUserSource(ctx context.Context, sourceCode string) (*GetMaUserSourceReply, string, error) {
	if strings.TrimSpace(c.maDomain) == "" {
		return nil, "", fmt.Errorf("upstream ma_domain is empty")
	}
	if strings.TrimSpace(sourceCode) == "" {
		return nil, "", fmt.Errorf("sourceCode is empty")
	}

	var (
		out  GetMaUserSourceReply
		body string
	)
	base := strings.TrimRight(c.maDomain, "/")
	reqURL := fmt.Sprintf("%s/external/sources/%s", base, url.PathEscape(sourceCode))

	res, err := c.httpClient.R().
		SetContext(WithRoute(ctx, "/external/sources/{sourceCode}")).
		SetResult(&out).
		Get(reqURL)
	if res != nil {
		body = string(res.Body())
	}
	if err != nil {
		return nil, body, err
	}
	return &out, body, nil
}

// GetMaUserByUuid calls GET /users/{uuid} (no auth).
func (c *Upstream) GetMaUserByUuid(ctx context.Context, uuid int64) (*GetMaUserByUuidReply, string, error) {
	if strings.TrimSpace(c.maDomain) == "" {
		return nil, "", fmt.Errorf("upstream ma_domain is empty")
	}
	if uuid <= 0 {
		return nil, "", fmt.Errorf("uuid must be greater than 0")
	}

	var (
		out  GetMaUserByUuidReply
		body string
	)
	base := strings.TrimRight(c.maDomain, "/")
	reqURL := fmt.Sprintf("%s/users/%d", base, uuid)

	res, err := c.httpClient.R().
		SetContext(WithRoute(ctx, "/users/{uuid}")).
		SetResult(&out).
		Get(reqURL)
	if res != nil {
		body = string(res.Body())
	}
	if err != nil {
		return nil, body, err
	}
	return &out, body, nil
}

func (c *Upstream) SyncTelemarketingTask(ctx context.Context, in *TelemarketingTaskSyncRequest) (*TelemarketingTaskSyncReply, string, error) {
	var (
		out  TelemarketingTaskSyncReply
		body string
	)

	res, err := c.httpClient.R().
		SetContext(WithRoute(ctx, "")).
		SetBody(in).
		SetResult(&out).
		Post(fmt.Sprintf("%s", c.telemarketingDomain))
	if res != nil {
		body = string(res.Body())
	}

	if err != nil {
		return nil, body, err
	}
	return &out, body, nil
}

func (c *Upstream) GetChinaUserBaseInfo(ctx context.Context, packageCode string, in *GetChinaUserBaseInfoRequest) (*GetChinaUserBaseInfoReply, string, error) {
	packageCode = strings.TrimSpace(packageCode)
	if packageCode == "" {
		return nil, "", fmt.Errorf("package is empty")
	}
	domain := strings.TrimSpace(c.chinaDomains[packageCode])
	if domain == "" {
		return nil, "", fmt.Errorf("upstream china_domains.%s is empty", packageCode)
	}
	if in == nil || in.UserID <= 0 {
		return nil, "", fmt.Errorf("userId must be greater than 0")
	}

	var (
		out  GetChinaUserBaseInfoReply
		body string
	)
	route := "/mapp/internal/user/get-customer-register-info"
	base := strings.TrimRight(domain, "/")
	reqURL := fmt.Sprintf("%s%s", base, route)

	res, err := c.httpClient.R().
		SetContext(WithRoute(ctx, route)).
		SetQueryParam("userId", fmt.Sprintf("%d", in.UserID)).
		SetQueryParam("package", packageCode).
		SetResult(&out).
		Get(reqURL)
	if res != nil {
		body = string(res.Body())
	}

	log.Context(ctx).Infof("GetChinaUserBaseInfo with packageCode<%v>, domain<%v>, userId<%v>, body<%v>", packageCode, domain, in.UserID, body)

	if err != nil {
		return nil, body, err
	}
	return &out, body, nil
}

func (c *Upstream) AddCrowdEvent(ctx context.Context, in *AddCrowdEventRequest) (*AddCrowdEventReply, string, error) {
	var (
		out  AddCrowdEventReply
		body string
	)

	res, err := c.httpClient.R().
		SetHeaders(crowedEventHeaders).
		SetContext(WithRoute(ctx, "/crowd-events")).
		SetBody(in).
		SetResult(&out).
		Post(fmt.Sprintf("%s/crowd-events", c.maManagerDomain))
	if res != nil {
		body = string(res.Body())
	}

	if err != nil {
		return nil, body, err
	}
	return &out, body, nil
}

func (c *Upstream) UpdateCrowdEvent(ctx context.Context, in *UpdateCrowdEventRequest) (*UpdateCrowdEventReply, string, error) {
	var (
		out  UpdateCrowdEventReply
		body string
	)

	res, err := c.httpClient.R().
		SetHeaders(crowedEventHeaders).
		SetContext(WithRoute(ctx, "/crowd-events/crowdCode/:crowdCode")).
		SetBody(in).
		SetResult(&out).
		Put(fmt.Sprintf("%s/crowd-events/crowdCode/%s", c.maManagerDomain, in.CrowdCode))
	if res != nil {
		body = string(res.Body())
	}

	if err != nil {
		return nil, body, err
	}
	return &out, body, nil
}

// turbo event

func (c *Upstream) TurboEventList(ctx context.Context, in *TurboEventListRequest) (*TurboEventListReply, error) {
	var out TurboEventListReply
	_, err := c.httpClient.R().
		SetContext(ctx).
		SetAuthScheme(turboAuthSchema).
		SetAuthToken(turboAuthorization(in.OpenSecret, nil)).
		SetResult(&out).
		Post(fmt.Sprintf("%s/manage/event/customize_get_all?project_id=%s", c.turboDomain, in.ProjectID))
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Upstream) TurboCustomEventTracking(ctx context.Context, in *TurboCustomEventTrackingRequest) (*TurboCustomEventTrackingReply, string, error) {
	buf := bytes.NewBuffer(nil)
	if err := json.NewEncoder(buf).Encode(in); err != nil {
		return nil, "", err
	}
	bodyBytes := buf.Bytes()

	var (
		maxRetries = 3
		out        TurboCustomEventTrackingReply
		body       string
	)

	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			time.Sleep(10 * time.Millisecond)
		}

		out = TurboCustomEventTrackingReply{}
		res, err := c.httpClient.R().
			SetHeaders(crowedEventHeaders).
			SetContext(ctx).
			SetAuthScheme(turboAuthSchema).
			SetAuthToken(turboAuthorization(in.OpenSecret, bodyBytes)).
			SetBody(bytes.NewReader(bodyBytes)).
			SetResult(&out).
			Post(fmt.Sprintf("%s/manage/event_tracking/custom?project_id=%s", c.turboDomain, in.ProjectID))
		if res != nil {
			body = string(res.Body())
		}
		if err != nil {
			return nil, body, err
		}
		if out.Code == 200 {
			return &out, body, nil
		}
		if out.Code != 2000 || attempt == maxRetries {
			return &out, body, fmt.Errorf("[%d]%s", out.Code, out.Msg)
		}
	}
	return &out, body, fmt.Errorf("[%d]%s", out.Code, out.Msg)
}

func (c *Upstream) TriggerTaskEvent(ctx context.Context, in *TriggerTaskEventRequest) (*TriggerTaskEventReply, string, error) {
	var (
		out  TriggerTaskEventReply
		body string
	)

	res, err := c.httpClient.R().
		SetContext(WithRoute(ctx, "/v1/task/event/trigger")).
		SetBody(in).
		SetResult(&out).
		Post(fmt.Sprintf("%s/v1/task/event/trigger", c.rightsDomain))
	if res != nil {
		body = string(res.Body())
	}

	if err != nil {
		return nil, body, err
	}
	return &out, body, nil
}

func turboAuthorization(openSecret string, body []byte) string {
	var (
		bodyMd5   = md5.Sum(body)
		bodyHex   = hex.EncodeToString(bodyMd5[:])
		authValue = md5.Sum([]byte(fmt.Sprintf("%s %s", openSecret, bodyHex)))
	)
	return hex.EncodeToString(authValue[:])
}
