package upstream

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUpstream_ReachTemplate(t *testing.T) {
	client, err := NewUpstream(&Config{
		SMSDomain:    "https://msgsvr-api-test.kuainiujinke.com",
		RightsDomain: "https://rights.starklotus.com",
	})
	assert.Nil(t, err)

	res, err := client.ReachTemplate(context.Background(), &ReachTemplateRequest{
		// ProductList: []string{"YCWA-A", "PAKVII"},
		ProductList: []string{"SENDGRID-TEST"},
		ChannelType: ChannelTypeEmail,
		// ChannelType: ChannelTypeViber,
		MessageType: "all",
	})
	assert.Nil(t, err)
	str, _ := json.Marshal(res)
	fmt.Println(string(str))
}

func TestUpstream_DistributeRights(t *testing.T) {
	client, err := NewUpstream(&Config{
		SMSDomain:    "https://msgsvr-api-test.kuainiujinke.com",
		RightsDomain: "https://rights.starklotus.com",
	})
	assert.Nil(t, err)

	res, _, err := client.DistributeRights(context.Background(), &DistributeRightsRequest{
		CouponCode:  "20260115C8372769040246#resource1",
		UserUUID:    812870878478991360,
		Source:      "test",
		Quantity:    1,
		OperationID: uuid.NewString(),
	})
	assert.Nil(t, err)
	str, _ := json.Marshal(res)
	fmt.Println(string(str))
}

func TestUpstream_DistributeRightsPack(t *testing.T) {
	client, err := NewUpstream(&Config{
		SMSDomain:    "https://msgsvr-api-test.kuainiujinke.com",
		RightsDomain: "https://rights.starklotus.com",
	})
	assert.Nil(t, err)

	res, _, err := client.DistributeRightsPack(context.Background(), &DistributeRightsPackRequest{
		Code:        "20260116R8902127373782",
		UserUUID:    812870878478991360,
		Source:      "test",
		OperationID: uuid.NewString(),
	})
	assert.Nil(t, err)
	str, _ := json.Marshal(res)
	fmt.Println(string(str))
}

func testUpstreamClient(t *testing.T, maDomain string) *Upstream {
	t.Helper()
	c, err := NewUpstream(&Config{
		SMSDomain:    "http://sms.test",
		RightsDomain: "http://rights.test",
		PushDomain:   "http://push.test",
		ChinaDomains: map[string]string{
			"strawberry": maDomain,
		},
		MaDomain: maDomain,
	})
	require.NoError(t, err)
	return c
}

func TestUpstream_GetMaUserSource(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			require.Equal(t, http.MethodGet, r.Method)
			require.True(t, strings.HasPrefix(r.URL.Path, "/external/sources/"))
			code := strings.TrimPrefix(r.URL.Path, "/external/sources/")
			require.Equal(t, "PH_CALL_202605", code)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"code":200,"message":"success","data":{"sourceCode":"PH_CALL_202605","sourceName":"菲律宾外呼 202605","status":"ACTIVE"}}`))
		}))
		t.Cleanup(srv.Close)

		client := testUpstreamClient(t, srv.URL)
		reply, body, err := client.GetMaUserSource(context.Background(), "PH_CALL_202605")
		require.NoError(t, err)
		require.NoError(t, reply.Error())
		require.Contains(t, body, `"sourceCode":"PH_CALL_202605"`)
		require.NotNil(t, reply.Data)
		assert.Equal(t, "PH_CALL_202605", reply.Data.SourceCode)
		assert.Equal(t, "菲律宾外呼 202605", reply.Data.SourceName)
		assert.Equal(t, MaUserSourceStatusActive, reply.Data.Status)
	})

	t.Run("business_not_found", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"code":500,"message":"source not found"}`))
		}))
		t.Cleanup(srv.Close)

		client := testUpstreamClient(t, srv.URL)
		reply, _, err := client.GetMaUserSource(context.Background(), "MISSING")
		require.Error(t, err)
		require.Nil(t, reply)
		assert.Contains(t, err.Error(), "source not found")
	})

	t.Run("http_status_not_ok", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "internal", http.StatusInternalServerError)
		}))
		t.Cleanup(srv.Close)

		client := testUpstreamClient(t, srv.URL)
		reply, _, err := client.GetMaUserSource(context.Background(), "ANY")
		require.Error(t, err)
		require.Nil(t, reply)
		assert.Contains(t, err.Error(), "expected 200")
	})

	t.Run("empty_ma_domain", func(t *testing.T) {
		client := testUpstreamClient(t, "")
		reply, body, err := client.GetMaUserSource(context.Background(), "X")
		require.Error(t, err)
		require.Nil(t, reply)
		assert.Empty(t, body)
		assert.Contains(t, err.Error(), "ma_domain is empty")
	})

	t.Run("empty_source_code", func(t *testing.T) {
		srv := httptest.NewServer(http.NotFoundHandler())
		t.Cleanup(srv.Close)
		client := testUpstreamClient(t, srv.URL)
		reply, body, err := client.GetMaUserSource(context.Background(), "  ")
		require.Error(t, err)
		require.Nil(t, reply)
		assert.Empty(t, body)
		assert.Contains(t, err.Error(), "sourceCode is empty")
	})

	t.Run("path_escape", func(t *testing.T) {
		var gotEscapedPath string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotEscapedPath = r.URL.EscapedPath()
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"code":200,"message":"success","data":{"sourceCode":"100%25off","sourceName":"n","status":"ACTIVE"}}`))
		}))
		t.Cleanup(srv.Close)

		client := testUpstreamClient(t, srv.URL)
		reply, _, err := client.GetMaUserSource(context.Background(), "100%off")
		require.NoError(t, err)
		require.NoError(t, reply.Error())
		// PathEscape encodes '%' so the segment is not split by the HTTP stack.
		assert.Equal(t, "/external/sources/100%25off", gotEscapedPath)
	})
}

func TestUpstream_GetMaUserSource_RealDomain(t *testing.T) {
	maDomain := os.Getenv("MA_DOMAIN")
	if strings.TrimSpace(maDomain) == "" {
		maDomain = "https://ma-user-center.starklotus.com"
	}

	sourceCode := os.Getenv("MA_SOURCE_CODE")
	if strings.TrimSpace(sourceCode) == "" {
		sourceCode = "沙和尚"
	}

	client := testUpstreamClient(t, maDomain)
	reply, body, err := client.GetMaUserSource(context.Background(), sourceCode)
	t.Logf("ma_domain=%s source_code=%s raw_body=%s", maDomain, sourceCode, body)
	t.Logf("reply=%#v", reply.Data)

	if err != nil {
		t.Logf("GetMaUserSource returned error: %v", err)
		return
	}

	require.NotNil(t, reply)
	require.NotNil(t, reply.Data)
	assert.Equal(t, sourceCode, reply.Data.SourceCode)
	assert.Equal(t, MaUserSourceStatusActive, reply.Data.Status)
}

func TestUpstream_GetMaUserByUuid(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			require.Equal(t, http.MethodGet, r.Method)
			require.Equal(t, "/users/47153523176955904", r.URL.Path)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"code":200,"message":"success","data":{"id":300000000000000001,"uuid":47153523176955904,"source":"MEX_APP","identityType":"PHONE","phone":"08****5678","phoneEncrypt":"enc_phone_hash","email":"a***@xx.com","emailEncrypt":"enc_email_hash","idCard":"3173****34","idCardEncrypt":"enc_id_card_hash","name":"T**","nameEncrypt":"enc_name_hash","firstName":"T**","firstNameEncrypt":"enc_first_name_hash","middleName":"","middleNameEncrypt":"","lastName":"J****","lastNameEncrypt":"enc_last_name_hash","status":"ACTIVE","createdBy":"operator","updatedBy":"operator","createdAt":1746770400,"updatedAt":1746772200}}`))
		}))
		t.Cleanup(srv.Close)

		client := testUpstreamClient(t, srv.URL)
		reply, body, err := client.GetMaUserByUuid(context.Background(), 47153523176955904)
		require.NoError(t, err)
		require.NoError(t, reply.Error())
		require.Contains(t, body, `"message":"success"`)
		require.NotNil(t, reply.Data)
		assert.Equal(t, int64(47153523176955904), reply.Data.UUID)
		assert.Equal(t, "MEX_APP", reply.Data.Source)
		assert.Equal(t, MaUserStatusActive, reply.Data.Status)
		assert.Equal(t, "enc_phone_hash", reply.Data.PhoneEncrypt)
	})

	t.Run("invalid_uuid", func(t *testing.T) {
		client := testUpstreamClient(t, "https://ma-user-center.starklotus.com")
		reply, body, err := client.GetMaUserByUuid(context.Background(), 0)
		require.Error(t, err)
		require.Nil(t, reply)
		assert.Empty(t, body)
		assert.Contains(t, err.Error(), "uuid must be greater than 0")
	})

	t.Run("bad_request_400", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"code":400,"message":"invalid uuid"}`))
		}))
		t.Cleanup(srv.Close)

		client := testUpstreamClient(t, srv.URL)
		reply, body, err := client.GetMaUserByUuid(context.Background(), 1)
		require.Error(t, err)
		require.Nil(t, reply)
		assert.Contains(t, err.Error(), "expected 200")
		assert.Contains(t, body, `"code":400`)
	})

	t.Run("not_found_404", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":404,"message":"user not found"}`))
		}))
		t.Cleanup(srv.Close)

		client := testUpstreamClient(t, srv.URL)
		reply, body, err := client.GetMaUserByUuid(context.Background(), 123)
		require.Error(t, err)
		require.Nil(t, reply)
		assert.Contains(t, err.Error(), "expected 200")
		assert.Contains(t, body, `"code":404`)
	})

	t.Run("internal_error_500", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"code":500,"message":"system error"}`))
		}))
		t.Cleanup(srv.Close)

		client := testUpstreamClient(t, srv.URL)
		reply, body, err := client.GetMaUserByUuid(context.Background(), 123)
		require.Error(t, err)
		require.Nil(t, reply)
		assert.Contains(t, err.Error(), "expected 200")
		assert.Contains(t, body, `"code":500`)
	})
}

func TestUpstream_GetMaUserByUuid_RealDomain(t *testing.T) {
	maDomain := os.Getenv("MA_DOMAIN")
	if strings.TrimSpace(maDomain) == "" {
		maDomain = "https://ma-user-center.starklotus.com"
	}

	uuidStr := os.Getenv("MA_USER_UUID")
	if strings.TrimSpace(uuidStr) == "" {
		uuidStr = "47986393071562752"
	}
	uuid, err := strconv.ParseInt(strings.TrimSpace(uuidStr), 10, 64)
	require.NoError(t, err, "MA_USER_UUID must be int64")
	require.Greater(t, uuid, int64(0), "MA_USER_UUID must be greater than 0")

	client := testUpstreamClient(t, maDomain)
	reply, body, err := client.GetMaUserByUuid(context.Background(), uuid)

	t.Logf("GetMaUserByUuid request: ma_domain=%s uuid=%d", maDomain, uuid)
	t.Logf("GetMaUserByUuid raw response: %s", body)
	if err != nil {
		t.Logf("GetMaUserByUuid error: %v", err)
		return
	}

	require.NotNil(t, reply)
	t.Logf("GetMaUserByUuid parsed response: code=%d message=%s", reply.Code, reply.Message)
	if reply.Data != nil {
		t.Logf("GetMaUserByUuid user: id=%d uuid=%d source=%s status=%s phone=%s email=%s",
			reply.Data.ID,
			reply.Data.UUID,
			reply.Data.Source,
			reply.Data.Status,
			reply.Data.Phone,
			reply.Data.Email,
		)
	}
}

func TestUpstream_GetChinaUserBaseInfo(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			require.Equal(t, http.MethodGet, r.Method)
			require.Equal(t, "/mapp/internal/user/get-customer-register-info", r.URL.Path)
			require.Equal(t, "1", r.URL.Query().Get("userId"))
			require.Equal(t, "strawberry", r.URL.Query().Get("package"))
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"code":0,"message":"","data":{"userId":301762046,"userName":"name_plain","gender":"m","registerPhone":"phone_plain","encRegisterPhone":"enc_phone","identityNo":"id_plain","registerTime":"2022-06-21 14:23:28","identityAddress":"identity_addr","residenceAddress":"residence_addr","registerChannel":"草莓","registerChannelCode":"strawberry_appstore","accountStatus":"active","canCancel":"true","lastLoanOrder":{"submitTime":"2026-05-13 17:15:42","status":"paid"}}}`))
		}))
		t.Cleanup(srv.Close)

		client := testUpstreamClient(t, srv.URL)
		reply, body, err := client.GetChinaUserBaseInfo(context.Background(), "strawberry", &GetChinaUserBaseInfoRequest{
			UserID: 1,
		})
		require.NoError(t, err)
		require.NoError(t, reply.Error())
		require.Contains(t, body, `"encRegisterPhone":"enc_phone"`)
		assert.Equal(t, int64(301762046), reply.Data.UserID)
		assert.Equal(t, "name_plain", reply.Data.UserName)
		assert.Equal(t, "m", reply.Data.Gender)
		assert.Equal(t, "phone_plain", reply.Data.RegisterPhone)
		assert.Equal(t, "enc_phone", reply.Data.EncRegisterPhone)
		assert.Equal(t, "id_plain", reply.Data.IdentityNo)
		assert.Equal(t, "2022-06-21 14:23:28", reply.Data.RegisterTime)
		assert.Equal(t, "identity_addr", reply.Data.IdentityAddress)
		assert.Equal(t, "residence_addr", reply.Data.ResidenceAddress)
		assert.Equal(t, "草莓", reply.Data.RegisterChannel)
		assert.Equal(t, "strawberry_appstore", reply.Data.RegisterChannelCode)
		assert.Equal(t, "active", reply.Data.AccountStatus)
		assert.Equal(t, "true", reply.Data.CanCancel)
		require.NotNil(t, reply.Data.LastLoanOrder)
		assert.Equal(t, "2026-05-13 17:15:42", reply.Data.LastLoanOrder.SubmitTime)
		assert.Equal(t, "paid", reply.Data.LastLoanOrder.Status)
	})

	t.Run("empty_china_domain", func(t *testing.T) {
		client := testUpstreamClient(t, "")
		reply, body, err := client.GetChinaUserBaseInfo(context.Background(), "strawberry", &GetChinaUserBaseInfoRequest{
			UserID: 1,
		})
		require.Error(t, err)
		require.Nil(t, reply)
		assert.Empty(t, body)
		assert.Contains(t, err.Error(), "china_domains.strawberry is empty")
	})

	t.Run("invalid_user_id", func(t *testing.T) {
		client := testUpstreamClient(t, "https://ma-user-center.starklotus.com")
		reply, body, err := client.GetChinaUserBaseInfo(context.Background(), "strawberry", &GetChinaUserBaseInfoRequest{
			UserID: 0,
		})
		require.Error(t, err)
		require.Nil(t, reply)
		assert.Empty(t, body)
		assert.Contains(t, err.Error(), "userId must be greater than 0")
	})

	t.Run("business_error", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"code":500,"message":"user not found"}`))
		}))
		t.Cleanup(srv.Close)

		client := testUpstreamClient(t, srv.URL)
		reply, body, err := client.GetChinaUserBaseInfo(context.Background(), "strawberry", &GetChinaUserBaseInfoRequest{
			UserID: 1,
		})
		require.Error(t, err)
		require.Nil(t, reply)
		assert.Contains(t, body, `"message":"user not found"`)
		assert.Contains(t, err.Error(), "user not found")
	})
}

func TestUpstream_EventList(t *testing.T) {
	client, err := NewUpstream(&Config{
		SMSDomain:    "https://msgsvr-api-test.kuainiujinke.com",
		RightsDomain: "https://msgsvr-api-test.kuainiujinke.com",
		PushDomain:   "https://msgsvr-api-test.kuainiujinke.com",
		TurboDomain:  "https://tls2s.allapp.link",
	})
	assert.Nil(t, err)

	res, err := client.TurboEventList(context.Background(), &TurboEventListRequest{
		ProjectID:  "d3cagk1rogtptij669vg",
		OpenSecret: "3c482d4dc4c855da1359b21ef9c00e0cec4738cf",
	})
	assert.Nil(t, err)
	str, _ := json.Marshal(res)
	fmt.Println(string(str))
}
