package response

import (
	stdHttp "net/http"
	"reflect"
	"time"

	"git.kuainiujinke.com/ma/channel-service/pkg/copier"
	"git.kuainiujinke.com/ma/channel-service/pkg/env"
	innErr "git.kuainiujinke.com/ma/channel-service/pkg/errors" // nolint
	"github.com/go-kratos/kratos/v2/encoding"
	"github.com/go-kratos/kratos/v2/encoding/json"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/transport/http"
)

const (
	contentTypeName  = "Content-Type"
	contentTypeValue = "application/json"
)

var nilData = map[string]interface{}{}

type CustomReply interface {
	Body() []byte
	ContentType() string
}

type BizResponse struct {
	Code    int32       `json:"code"`
	Reason  string      `json:"reason"`
	Message string      `json:"message"`
	Time    int64       `json:"time"`
	Data    interface{} `json:"data"`
}

func ResponseEncoder(w http.ResponseWriter, r *stdHttp.Request, v interface{}) error { // nolint
	if v == nil {
		return writeResponse(w, r, fromData(v))
	}

	if rd, ok := v.(http.Redirector); ok {
		url, code := rd.Redirect()
		stdHttp.Redirect(w, r, url, code)
		return nil
	}

	if res, ok := v.(CustomReply); ok {
		w.Header().Set(contentTypeName, res.ContentType())
		_, err := w.Write(res.Body())
		return err
	}
	return writeResponse(w, r, fromData(v))
}

func ErrorEncoder(w http.ResponseWriter, r *stdHttp.Request, err error) {
	_ = writeResponse(w, r, fromError(errors.FromError(err)))
}

func writeResponse(w http.ResponseWriter, _ *stdHttp.Request, body interface{}) error {
	// use json,should select codec use accept_type
	codec := encoding.GetCodec(json.Name)
	data, err := codec.Marshal(body)
	if err != nil {
		return err
	}

	w.Header().Set(contentTypeName, contentTypeValue)
	_, err = w.Write(data)
	return err
}

func fromData(data interface{}) *BizResponse {
	if data == nil {
		return &BizResponse{
			Code: stdHttp.StatusOK,
			Time: time.Now().Unix(),
			Data: nilData,
		}
	}

	typ := reflect.TypeOf(data)
	if typ.Kind() == reflect.Ptr {
		typ = typ.Elem()
	}

	out := reflect.New(typ)
	err := copier.CopyWithOptional(out.Interface(), data,
		copier.WithDeepCopyOption(),
		copier.WithInitNilSlice())
	if err != nil {
		return fromError(errors.FromError(err))
	}

	return &BizResponse{
		Code: stdHttp.StatusOK,
		Time: time.Now().Unix(),
		Data: out.Interface(),
	}
}

func fromError(err *errors.Error) *BizResponse {
	if err == nil {
		return fromData(nil)
	}

	// invalid args
	if err.Code == 400 && err.Reason == "CODEC" {
		return &BizResponse{
			Code:    stdHttp.StatusBadRequest,
			Message: err.Error(),
			Reason:  innErr.BadRequestReason,
			Time:    time.Now().Unix(),
			Data:    nilData,
		}
	}

	// use interval server err of production env,can not expose err detail to client
	if env.Mode() == env.ProdMode && err.Code == 500 {
		return &BizResponse{
			Code:    stdHttp.StatusInternalServerError,
			Message: innErr.InternalServerReason,
			Reason:  innErr.InternalServerReason,
			Time:    time.Now().Unix(),
			Data:    nilData,
		}
	}

	return &BizResponse{
		Code:    err.Code,
		Message: err.Message,
		Reason:  err.Reason,
		Time:    time.Now().Unix(),
		Data:    nilData,
	}
}
