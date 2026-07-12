package delay_queue // nolint

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-resty/resty/v2"
)

type Config struct {
	Namespace string        `json:"namespace"`
	Token     string        `json:"token"`
	Domain    string        `json:"domain"`
	Retry     int           `json:"retry"`
	BackOff   time.Duration `json:"back_off"`
}

type Client struct {
	*Config
	httpClient *resty.Client
	stop       chan struct{}
}

func NewClient(c *Config) *Client {
	if c.Retry <= 0 {
		c.Retry = 3
	}

	if c.BackOff <= 0 {
		c.BackOff = time.Millisecond * 100
	}

	return &Client{
		Config: c,
		httpClient: resty.New().
			SetRetryCount(c.Retry).
			SetRetryAfter(func(_ *resty.Client, _ *resty.Response) (time.Duration, error) {
				return c.BackOff, nil
			}).
			AddRetryCondition(RetryCondition).
			OnBeforeRequest(BeforeRequestWrap(c.Token)).
			OnAfterResponse(AfterResponse),
		stop: make(chan struct{}),
	}
}

func (c *Client) Publish(ctx context.Context, in *PublishParams) (*PublishReply, error) {
	out := &PublishReply{}
	res, err := c.httpClient.R().
		SetContext(ctx).
		SetQueryParams(map[string]string{
			"ttl":   strconv.Itoa(int(in.TTLSecond)),
			"tries": strconv.Itoa(int(in.Tries)),
			"delay": strconv.Itoa(int(in.DelaySecond)),
		}).
		SetResult(out).
		SetBody(in.Data).
		Put(fmt.Sprintf("%s/api/%s/%s", c.Domain, c.Namespace, in.Queue))
	if err != nil {
		return nil, err
	}

	if res.StatusCode() != http.StatusCreated {
		return nil, fmt.Errorf("delay_queue[publish] status code: %d, invalid response: %s", res.StatusCode(), res.String())
	}
	return out, nil
}

type Do func(c *Client, job *Job)

func (c *Client) Start(queue string, do Do) error {
	go func() {
		ticker := time.NewTicker(time.Second * 1)
		for {
			select {
			case <-ticker.C:
				jobs, err := c.Consume(queue)
				if err != nil {
					log.Errorf("delay_queue: consume error: %s", err.Error())
					continue
				}

				for _, job := range jobs {
					if job.ID == "" {
						continue
					}
					do(c, job)
				}
			case <-c.stop:
				return
			}
		}
	}()
	return nil
}

func (c *Client) Stop() {
	close(c.stop)
}

func (c *Client) Consume(queue string, queues ...string) ([]*Job, error) {
	q := []string{queue}
	if len(queues) > 0 {
		q = append(q, queues...)
	}

	res, err := c.httpClient.R().
		SetQueryParams(map[string]string{
			"timeout": "10",
			"tries":   "60",
			"count":   "10",
		}).
		Get(fmt.Sprintf("%s/api/%s/%s", c.Domain, c.Namespace, strings.Join(q, ",")))
	if err != nil {
		return nil, err
	}

	body := strings.TrimSpace(string(res.Body()))
	if strings.HasPrefix(body, "{") && strings.HasSuffix(body, "}") {
		var job Job
		err = json.Unmarshal([]byte(body), &job)
		if err != nil {
			return nil, err
		}

		if err = job.Check(); err != nil {
			return nil, err
		}
		return []*Job{&job}, nil
	}

	var out []*Job
	err = json.Unmarshal([]byte(body), &out)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *Client) Commit(job *Job) error {
	res, err := c.httpClient.R().
		SetContext(context.Background()).
		Delete(fmt.Sprintf("%s/api/%s/%s/job/%s", c.Domain, c.Namespace, job.Queue, job.ID))
	if err != nil {
		return err
	}

	if res.StatusCode() != http.StatusNoContent {
		return fmt.Errorf("delay_queue ack status <%v>", res.StatusCode())
	}
	return nil
}
