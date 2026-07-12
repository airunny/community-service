package upstream

import (
	"crypto/md5"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
)

type CheckResponse interface {
	Error() error
}

// ===================== ReachTemplate =====================

type ChannelType string

const (
	ChannelTypeSMS      ChannelType = "sms"
	ChannelTypeEmail    ChannelType = "email"
	ChannelTypeWhatsApp ChannelType = "whatsApp"
	ChannelTypeViber    ChannelType = "Viber"
	ChannelTypeRCS      ChannelType = "rcs"
	ChannelTypePush     ChannelType = "appPush"
	ChannelTypeIVR      ChannelType = "IVR"
	ChannelTypeIVRAI    ChannelType = "IVR-AI"
)

type MessageType string

const (
	MessageTypeAll MessageType = "all"
	MessageTypeAI  MessageType = "AI"
	MessageTypeIVR MessageType = "IVR"
)

type ReachTemplateRequest struct {
	Sign            string      `json:"sign,omitempty"`
	ProductList     []string    `json:"product_list,omitempty"`
	ChannelType     ChannelType `json:"channel_type,omitempty"`
	MessageType     MessageType `json:"message_type,omitempty"`
	TemplateName    string      `json:"template_name,omitempty"`
	TemplateVersion int32       `json:"template_version,omitempty"`
	StartTime       string      `json:"start_time,omitempty"`
	EndTime         string      `json:"end_time,omitempty"`
}

func (s *ReachTemplateRequest) SetSign() {
	values := make([]string, 0, len(s.ProductList)+1)
	values = append(values, s.ProductList...)
	sort.Strings(values)
	values = append(values, string(s.ChannelType))

	h := md5.New()
	h.Write([]byte(strings.Join(values, "|")))
	s.Sign = base64.StdEncoding.EncodeToString([]byte(hex.EncodeToString(h.Sum(nil))))
}

type Template struct {
	ID           int32    `json:"id"`
	TemplateName string   `json:"template_name"`
	Type         string   `json:"type"`
	Content      string   `json:"content"`
	Desc         string   `json:"desc"`
	Params       []string `json:"params"`
	Status       string   `json:"status"`
	Version      int32    `json:"version"`
	ApplyUser    string   `json:"apply_user"`
	AuditUser    string   `json:"audit_user"`
	CreatedAt    string   `json:"created_at"`
	ProductCode  string   `json:"product_code"`
	ChannelType  string   `json:"channel_type"`
	MessageType  string   `json:"message_type"`
}

type ReachTemplateReply struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func (c *ReachTemplateReply) Error() error {
	if c.Code != 0 {
		return fmt.Errorf("code:%d,message:%s", c.Code, c.Message)
	}
	return nil
}

func (c *ReachTemplateReply) Templates() ([]*Template, error) {
	if strings.ToLower(c.Message) != "success" {
		return []*Template{}, nil
	}
	var templates []*Template
	err := json.Unmarshal(c.Data, &templates)
	return templates, err
}

// ===================== Reach =====================

type ReachType string

const (
	ReachTypeSMS      ReachType = "sms"
	ReachTypeEmail    ReachType = "email"
	ReachTypePush     ReachType = "push"
	ReachTypeWhatsApp ReachType = "whatsapp"
	ReachTypeViber    ReachType = "viber"
	ReachTypeRCS      ReachType = "rcs"
	ReachTypeIVR      ReachType = "ivr"
)

type ReachRequest struct {
	RequestSource  string                 `json:"request_source"`
	SafeMobile     string                 `json:"safe_mobile"`
	AppCode        string                 `json:"app_code"`
	TemplateName   string                 `json:"template_name"`
	Version        string                 `json:"version"`
	MerchantKey    string                 `json:"merchant_key"`
	TemplateParams map[string]interface{} `json:"template_params"`
	Async          bool                   `json:"async"`
	Type           ReachType              `json:"type"`
	UserUUID       int64                  `json:"user_uuid,omitempty"` // 仅IVR场景使用
	ExtendInfo     map[string]interface{} `json:"extend_info"`
}

type IVRReachRequest struct {
	MerchantKey  string   `json:"ivr_merchant_key"`
	AppCode      string   `json:"ivr_app_code"`
	TemplateName string   `json:"ivr_template_name"`
	Jobs         []IVRJob `json:"jobs"`
}

type IVRJob struct {
	SafeMobile string                 `json:"safe_mobile"`
	Args       map[string]interface{} `json:"args"`
	ExtendInfo map[string]interface{} `json:"extend_info"`
}

type ReachData struct {
	ChannelCode     interface{} `json:"channel_code"`
	ChannelMessage  string      `json:"channel_message"`
	ChannelKey      string      `json:"channel_key"`
	SmsVoiceKey     string      `json:"sms_voice_key"`
	ChannelResponse interface{} `json:"channel_response"`
	RequestID       string      `json:"requestId"`
}

type ReachReply struct {
	Code    int       `json:"code"`
	Message string    `json:"message"`
	Data    ReachData `json:"data"`
}

func (c *ReachReply) Error() error {
	if c.Code != 0 {
		return fmt.Errorf("code:%d,message:%s", c.Code, c.Message)
	}
	return nil
}

// ===================== MexicoPushSend =====================

type MexicoPushSendRequest struct {
	UserUUID     int64  `json:"userUUID"`
	AppPackage   string `json:"appPackage"`
	TemplateCode string `json:"templateCode"`
	Flag         string `json:"flag"`
	Title        string `json:"title"`
	Content      string `json:"content"`
}

type MexicoPushSendData struct {
	MessageID string `json:"messageId"`
}

type MexicoPushSendReply struct {
	Code    int                 `json:"code"`
	Message string              `json:"message"`
	Data    *MexicoPushSendData `json:"data"`
}

func (c *MexicoPushSendReply) Error() error {
	if c.Code != 0 {
		return fmt.Errorf("code:%d,message:%s", c.Code, c.Message)
	}
	return nil
}

// ===================== PushSend =====================

type PushSendRequest struct {
	MerchantKey    string                 `json:"merchant_key"`
	AppCode        string                 `json:"app_code"`
	AppID          string                 `json:"app_id"`
	UserID         string                 `json:"user_id"`
	TemplateName   string                 `json:"template_name"`
	TemplateParams map[string]interface{} `json:"template_params,omitempty"`
	ExtendInfo     map[string]interface{} `json:"extend_info,omitempty"`
}

type PushSendData struct {
	RequestID string `json:"request_id"`
}

type PushSendReply struct {
	Code    int           `json:"code"`
	Message string        `json:"message"`
	Data    *PushSendData `json:"data"`
}

func (c *PushSendReply) Error() error {
	if c.Code != 0 {
		return fmt.Errorf("code:%d,message:%s", c.Code, c.Message)
	}
	return nil
}

// ===================== TelemarketingTaskSync =====================

type TelemarketingTaskSyncRequest struct {
	ActivityKey   string `json:"activityKey"`
	AppSource     string `json:"appSource"`
	BatchNumber   string `json:"batchNumber"`
	Channel       string `json:"channel"`
	CustomerName  string `json:"customerName"`
	CustomerPhone string `json:"customerPhone"`
	FromSystem    string `json:"fromSystem"`
	ImportSource  string `json:"importSource"`
	Tag           string `json:"tag"`
	UserUUID      string `json:"userUuid,omitempty"`
	Score         string `json:"score"`
}

type TelemarketingTaskSyncReply struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (c *TelemarketingTaskSyncReply) Error() error {
	if c.Code != 0 {
		return fmt.Errorf("code:%d,message:%s", c.Code, c.Message)
	}
	return nil
}

// ===================== DistributeRights =====================

type DistributeRightsRequest struct {
	Namespace     string `json:"namespace"`
	CouponCode    string `json:"couponCode"`
	UserUUID      int64  `json:"userUUID"`
	Source        string `json:"source"`
	Quantity      int32  `json:"quantity"`
	OperationID   string `json:"operationId"`
	TaskIndicator string `json:"taskIndicator"`
}

type DistributeRightsData struct {
	UserCouponCodes []string `json:"userCouponCodes"`
}

type DistributeRightsReply struct {
	Code    int                   `json:"code"`
	Message string                `json:"message"`
	Reason  string                `json:"reason"`
	Data    *DistributeRightsData `json:"data"`
}

func (c *DistributeRightsReply) Error() error {
	if c.Code != http.StatusOK {
		return fmt.Errorf("code:%d,message:%s", c.Code, c.Message)
	}
	return nil
}

// ===================== DistributeRightsPack =====================

type DistributeRightsPackRequest struct {
	Namespace   string `json:"namespace"`
	Code        string `json:"code"`
	UserUUID    int64  `json:"userUUID"`
	Source      string `json:"source"`
	OperationID string `json:"operationId"`
}

type DistributeRightsPackData struct {
	UserRightsPackID int `json:"userRightsPackId"`
}

type DistributeRightsPackReply struct {
	Code    int                       `json:"code"`
	Message string                    `json:"message"`
	Reason  string                    `json:"reason"`
	Data    *DistributeRightsPackData `json:"data"`
}

func (c *DistributeRightsPackReply) Error() error {
	if c.Code != http.StatusOK {
		return fmt.Errorf("code:%d,message:%s", c.Code, c.Message)
	}
	return nil
}

// ===================== DistributeRightsPack =====================

type CallbackRequest struct {
	CallbackURL string      `json:"callback_url"`
	Body        interface{} `json:"body"`
}

type CallbackReply struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (c *CallbackReply) Error() error {
	if c.Code != http.StatusOK {
		return fmt.Errorf("code:%d,message:%s", c.Code, c.Message)
	}
	return nil
}

// ===================== DecryptPlain =====================
type DecryptPlainHash struct {
	Hash string `json:"hash"`
}

type DecryptPlainReply struct {
	Code    int               `json:"code"`
	Message string            `json:"message"`
	Data    map[string]string `json:"data"`
}

func (c *DecryptPlainReply) Error() error {
	if c.Code != 0 {
		return fmt.Errorf("code:%d,message:%s", c.Code, c.Message)
	}
	return nil
}

// ===================== GetThailand =====================
type ThailandUserData struct {
	PhoneEncrypt       string `json:"phoneEncrypt"`
	EmailEncrypt       string `json:"emailEncrypt"`
	NameEncrypt        string `json:"nameEncrypt"`
	FullNameEncrypt    string `json:"fullNameEncrypt"`
	NicknameEncrypt    string `json:"nicknameEncrypt"`
	EnglishNameEncrypt string `json:"englishNameEncrypt"`
	FirstNameThEncrypt string `json:"firstNameThEncrypt"`
	Gender             string `json:"gender"`
}

// ===================== GetPhilippine =====================

type GetPhilippineUserRequest struct {
	UserUUID   string `json:"user_uuid"`
	FromSystem string `json:"from_system"`
}

type PhilippineUserData struct {
	FirstName     string `json:"firstName"`
	MiddleName    string `json:"middleName"`
	LastName      string `json:"lastName"`
	FullName      string `json:"fullName"`
	DistrictName  string `json:"districtName"`
	LivingURL     string `json:"livingUrl"`
	IdentityFront string `json:"identityFront"`
	IdentityBack  string `json:"identityBack"`
	Address       string `json:"address"`
	IdentityType  int    `json:"identityType"`
	Birthday      string `json:"birthday"`
	Phone         string `json:"phone"`
	Email         string `json:"email"`
	IDNumber      string `json:"idNumber"`
	Gender        string `json:"gender"`
	Source        int    `json:"source"`
}

type GetPhilippineUserReply struct {
	Code    int                `json:"code"`
	Message string             `json:"msg"`
	Data    PhilippineUserData `json:"data"`
}

func (c *GetPhilippineUserReply) Error() error {
	if c.Code != 0 {
		return fmt.Errorf("code:%d,message:%s", c.Code, c.Message)
	}
	return nil
}

type GetPakistanUserRequest struct {
	UserUUID int64 `json:"user_uuid"`
}

type PakistanUserContact struct {
	ContactNameEncrypt  string `json:"contact_name_encrypt"`
	ContactPhoneEncrypt string `json:"contact_phone_encrypt"`
	ContactRelationship int    `json:"contact_relationship"`
}

type PakistanUserData struct {
	NameEncrypt            string                `json:"name_encrypt"`
	FatherNameEncrypt      string                `json:"father_name_encrypt"`
	Gender                 string                `json:"gender"`
	PhoneEncrypt           string                `json:"phone_encrypt"`
	EmailEncrypt           string                `json:"email_encrypt"`
	IDNumberEncrypt        string                `json:"id_number_encrypt"`
	BankCardMethod         int                   `json:"bank_card_method"`
	BankCardBankName       string                `json:"bank_card_bank_name"`
	BankCardBankCode       string                `json:"bank_card_bank_code"`
	BankCardAccountEncrypt string                `json:"bank_card_account_encrypt"`
	BankCardPhoneEncrypt   string                `json:"bank_card_phone_encrypt"`
	IDCardAddressEncrypt   string                `json:"id_card_address_encrypt"`
	Contacts               []PakistanUserContact `json:"contacts"`
}

type GetPakistanUserReply struct {
	Code    int              `json:"code"`
	Message string           `json:"msg"`
	Data    PakistanUserData `json:"data"`
}

// ===================== GetIndonesia =====================

type GetIndonesiaUserRequest struct {
	UserUUID string `json:"user_uuid"`
}

type IndonesiaUserData struct {
	LoanPurposeId       int    `json:"loan_purpose_id"`       // 贷款用途
	FullNameEncrypt     string `json:"full_name_encrypt"`     // 姓名
	IDCardTypeId        int    `json:"idcard_type_id"`        // 证件类型
	IDDardNumberEncrypt string `json:"idcard_number_encrypt"` // 证件号
	PhoneEncrypt        string `json:"phone_encrypt"`         // 手机号
	Age                 int    `json:"age"`                   // 年龄
	GenderId            int    `json:"gender_id"`             // 性别
	BirthPlace          string `json:"birth_place"`           // 出生地
	Birthday            string `json:"birthday"`              // 生日
	ReligionId          int    `json:"religion_id"`           // 宗教
	MarriageId          int    `json:"marriage_id"`           // 婚姻
	EducationId         int    `json:"education_id"`          // 学历
	HomeAddressEncrypt  string `json:"home_address_encrypt"`  // 居住地址
	ModelLevel          int    `json:"model_level"`           // 模型档位 1-10
	CustomerType        string `json:"customer_type"`         // 客群，new or old
	Nationality         string `json:"nationality"`           // 国籍
	WorkingYearsId      int    `json:"working_years_id"`      // 工作年限
	KtpUrl              string `json:"ktp_url"`               // KTP 照片（url 有时效性）
	FaceUrl             string `json:"face_url"`              // 人脸照片（url 有时效性）
	EmailEncrypt        string `json:"email_encrypt"`         // email
}

type GetIndonesiaUserReply struct {
	Code    int               `json:"code"`
	Message string            `json:"msg"`
	Data    IndonesiaUserData `json:"data"`
}

func (c *GetIndonesiaUserReply) Error() error {
	if c.Code != 0 {
		return fmt.Errorf("code:%d,message:%s", c.Code, c.Message)
	}
	return nil
}

// ===================== GetMaUserSource =====================

// MaUserSourceStatus mirrors upstream documentation values.
type MaUserSourceStatus string

const (
	MaUserSourceStatusActive   MaUserSourceStatus = "ACTIVE"   // 启用
	MaUserSourceStatusDisabled MaUserSourceStatus = "DISABLED" // 禁用
)

// MaUserSourceData is the `data` object for GET /external/sources/{sourceCode}.
type MaUserSourceData struct {
	SourceCode string             `json:"sourceCode"`
	SourceName string             `json:"sourceName"`
	Status     MaUserSourceStatus `json:"status"`
}

type GetMaUserSourceReply struct {
	Code    int               `json:"code"`
	Message string            `json:"message"`
	Data    *MaUserSourceData `json:"data"`
}

func (r *GetMaUserSourceReply) Error() error {
	if r.Code != http.StatusOK {
		return fmt.Errorf("code:%d,message:%s", r.Code, r.Message)
	}
	return nil
}

// ===================== GetMaUserByUuid =====================

type MaUserIdentityType string
type MaUserStatus string

const (
	MaUserIdentityTypePhone  MaUserIdentityType = "PHONE"
	MaUserIdentityTypeEmail  MaUserIdentityType = "EMAIL"
	MaUserIdentityTypeIDCard MaUserIdentityType = "ID_CARD"
)

const (
	MaUserStatusActive   MaUserStatus = "ACTIVE"
	MaUserStatusDisabled MaUserStatus = "DISABLED"
)

type MaUserDetailData struct {
	ID                int64              `json:"id"`
	UUID              int64              `json:"uuid"`
	Source            string             `json:"source"`
	IdentityType      MaUserIdentityType `json:"identityType"`
	Phone             string             `json:"phone"`
	PhoneEncrypt      string             `json:"phoneEncrypt"`
	Email             string             `json:"email"`
	EmailEncrypt      string             `json:"emailEncrypt"`
	IDCard            string             `json:"idCard"`
	IDCardEncrypt     string             `json:"idCardEncrypt"`
	Name              string             `json:"name"`
	NameEncrypt       string             `json:"nameEncrypt"`
	FirstName         string             `json:"firstName"`
	FirstNameEncrypt  string             `json:"firstNameEncrypt"`
	MiddleName        string             `json:"middleName"`
	MiddleNameEncrypt string             `json:"middleNameEncrypt"`
	LastName          string             `json:"lastName"`
	LastNameEncrypt   string             `json:"lastNameEncrypt"`
	Status            MaUserStatus       `json:"status"`
	CreatedBy         string             `json:"createdBy"`
	UpdatedBy         string             `json:"updatedBy"`
	CreatedAt         int64              `json:"createdAt"`
	UpdatedAt         int64              `json:"updatedAt"`
}

type GetMaUserByUuidReply struct {
	Code    int               `json:"code"`
	Message string            `json:"message"`
	Data    *MaUserDetailData `json:"data"`
}

func (r *GetMaUserByUuidReply) Error() error {
	if r.Code != http.StatusOK {
		return fmt.Errorf("code:%d,message:%s", r.Code, r.Message)
	}
	return nil
}

// ===================== GetChinaUserBaseInfo =====================

type GetChinaUserBaseInfoRequest struct {
	UserID int64 `json:"userId"`
}

type ChinaUserBaseInfoData struct {
	UserID              int64               `json:"userId"`
	UserName            string              `json:"userName"`
	Gender              string              `json:"gender"`
	RegisterPhone       string              `json:"registerPhone"`
	EncRegisterPhone    string              `json:"encRegisterPhone"`
	IdentityNo          string              `json:"identityNo"`
	RegisterTime        string              `json:"registerTime"`
	IdentityAddress     string              `json:"identityAddress"`
	ResidenceAddress    string              `json:"residenceAddress"`
	RegisterChannel     string              `json:"registerChannel"`
	RegisterChannelCode string              `json:"registerChannelCode"`
	AccountStatus       string              `json:"accountStatus"`
	CanCancel           string              `json:"canCancel"`
	LastLoanOrder       *ChinaLastLoanOrder `json:"lastLoanOrder"`
}

type ChinaLastLoanOrder struct {
	SubmitTime string `json:"submitTime"`
	Status     string `json:"status"`
}

type GetChinaUserBaseInfoReply struct {
	Code    int                   `json:"code"`
	Message string                `json:"message"`
	Data    ChinaUserBaseInfoData `json:"data"`
}

func (c *GetChinaUserBaseInfoReply) Error() error {
	if c.Code != 0 {
		return fmt.Errorf("code:%d,message:%s", c.Code, c.Message)
	}
	return nil
}

type AddCrowdEventRequest struct {
	CrowdCode string `json:"crowdCode"`
	CrowdName string `json:"crowdName"`
	Source    string `json:"source"`
}

type AddCrowdEventReply struct {
	Code    int    `json:"code"`
	Reason  string `json:"reason"`
	Message string `json:"message"`
}

func (r *AddCrowdEventReply) Error() error {
	if r.Code != http.StatusOK {
		return fmt.Errorf("code:%d,message:%s,reason:%s", r.Code, r.Message, r.Reason)
	}
	return nil
}

type UpdateCrowdEventRequest struct {
	CrowdCode    string `json:"crowdCode"`
	NewCrowdCode string `json:"newCrowdCode"`
	CrowdName    string `json:"crowdName"`
	Source       string `json:"source"`
}

type UpdateCrowdEventReply struct {
	Code    int    `json:"code"`
	Reason  string `json:"reason"`
	Message string `json:"message"`
}

func (r *UpdateCrowdEventReply) Error() error {
	if r.Code != http.StatusOK {
		return fmt.Errorf("code:%d,message:%s,reason:%s", r.Code, r.Message, r.Reason)
	}
	return nil
}

// turbo event

type TurboEventListRequest struct {
	ProjectID  string `json:"-"`
	OpenSecret string `json:"-"`
}

type TurboEventCustomKey struct {
	KeyId   int    `json:"key_id"`
	KeyName string `json:"key_name"`
}

type TurboEventEventLang struct {
	LangFlag   string `json:"lang_flag"`
	IsDefault  int    `json:"is_default"`
	WebUrl     string `json:"web_url"`
	ExtraParam string `json:"extra_param"`
}

type TurboEvent struct {
	EventId       int                   `json:"event_id"`
	EventShowName string                `json:"event_show_name"`
	EventName     string                `json:"event_name"`
	CreateTime    int                   `json:"create_time"`
	CustomKey     []TurboEventCustomKey `json:"custom_key"`
	EventLang     []TurboEventEventLang `json:"event_lang"`
}

type TurboEventListData struct {
	List []TurboEvent `json:"list"`
}

type TurboEventListReply struct {
	Code int                `json:"code"`
	Msg  string             `json:"msg"`
	Data TurboEventListData `json:"data"`
}

func (r *TurboEventListReply) Error() error {
	if r.Code != http.StatusOK {
		return fmt.Errorf("[%d]%s", r.Code, r.Msg)
	}
	return nil
}

type TurboCustomEventTrackingUseData struct {
	Language string   `json:"language"`
	Tags     []string `json:"tags"`
}

type TurboCustomEventTrackingCustomData struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type TurboCustomEventTrackingRequest struct {
	ProjectID  string                                `json:"-"`
	OpenSecret string                                `json:"-"`
	RequestId  string                                `json:"request_id"`
	UserId     string                                `json:"user_id"`
	Event      string                                `json:"event"`
	UserData   *TurboCustomEventTrackingUseData      `json:"user_data"`
	CustomData []*TurboCustomEventTrackingCustomData `json:"custom_data"`
}

type TurboCustomEventTrackingReply struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data struct {
		LinkHashId string `json:"link_hash_id"`
	} `json:"data"`
}
type MexicoUserData struct {
	PhoneEncrypt     string `json:"phoneEncrypt"`
	EmailEncrypt     string `json:"emailEncrypt"`
	SchoolName       string `json:"schoolName"`
	LastNameEncrypt  string `json:"lastNameEncrypt"`
	FirstNameEncrypt string `json:"firstNameEncrypt"`
	Gender           string `json:"gender"`
}

type TriggerTaskEventRequest struct {
	UserUuid    string                 `json:"userUuid"`
	TaskId      uint                   `json:"taskId"`
	EventKey    string                 `json:"eventKey"`
	OperationId string                 `json:"operationId"`
	Extend      map[string]interface{} `json:"extend"`
}

type TriggerTaskEventReply struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Reason  string `json:"reason"`
}

func (c *TriggerTaskEventReply) Error() error {
	if c.Code != http.StatusOK {
		return fmt.Errorf("code:%d,message:%s", c.Code, c.Message)
	}
	return nil
}
