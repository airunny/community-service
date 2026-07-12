package delay_queue // nolint

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNewClient(t *testing.T) {
	cli := NewClient(&Config{
		Namespace: "action",
		Token:     "01KGKS5ZNVKTQMKS7CGM7QA27Y",
		Domain:    "http://127.0.0.1:7777",
		Retry:     3,
		BackOff:   time.Millisecond * 100,
	})

	res, err := cli.Publish(context.Background(), &PublishParams{
		Queue:       "coupon-expire",
		Data:        "222",
		TTLSecond:   10 + 3600,
		Tries:       1,
		DelaySecond: 10,
	})
	assert.Nil(t, err)
	fmt.Println(res.JobID)
}

func TestConsumer(t *testing.T) {
	cli := NewClient(&Config{
		Namespace: "action",
		Token:     "01KGKZBADKMP4C4BK9BQCYFD72",
		Domain:    "http://127.0.0.1:7777",
		Retry:     3,
		BackOff:   time.Millisecond * 100,
	})

	err := cli.Start("coupon-expire", func(c *Client, job *Job) {
		defer func() {
			_ = c.Commit(job)
		}()
		data, _ := base64.StdEncoding.DecodeString(job.Data)
		job.Data = string(data)
		str, _ := json.Marshal(job)
		fmt.Println("数据：", string(str))
	})
	assert.Nil(t, err)
	select {}
}
