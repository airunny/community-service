package delay_queue // nolint

import (
	"net/http"

	"github.com/go-resty/resty/v2"
)

func BeforeRequestWrap(token string) resty.RequestMiddleware {
	return func(_ *resty.Client, request *resty.Request) error {
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("Accept", "application/json")
		request.Header.Set("X-Token", token)
		return nil
	}
}

func AfterResponse(_ *resty.Client, response *resty.Response) error {
	ret := response.Result()
	if check, ok := ret.(CheckResponse); ok {
		return check.Check()
	}
	return nil
}

func RetryCondition(response *resty.Response, _ error) bool {
	return response.StatusCode() >= http.StatusInternalServerError
}
