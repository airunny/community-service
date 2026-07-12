package delay_queue // nolint

import "fmt"

type CheckResponse interface {
	Check() error
}

type CommonResponse struct {
	Error   string `json:"error"`
	Message string `json:"msg"`
}

func (c CommonResponse) Check() error {
	if c.Error != "" {
		return fmt.Errorf("delay_queue error: %s, msg: %s", c.Error, c.Message)
	}
	return nil
}

type Job struct {
	CommonResponse
	Namespace   string `json:"namespace"`
	Queue       string `json:"queue"`
	ID          string `json:"job_id"`
	Data        string `json:"data"`
	TTL         int64  `json:"ttl"`
	ElapsedMS   int64  `json:"elapsed_ms"`
	RemainTries int64  `json:"remain_tries"`
}

type PublishParams struct {
	Queue       string `json:"queue"`
	Data        string `json:"data"`
	TTLSecond   int64  `json:"ttlSecond"`
	Tries       int64  `json:"tries"`
	DelaySecond int64  `json:"delaySecond"`
}

type PublishReply struct {
	CommonResponse
	JobID string `json:"job_id"`
}
