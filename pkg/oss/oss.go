package oss

import (
	"errors"
	"fmt"
	"io"
	"path"
	"strings"
	"time"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
	"github.com/denverdino/aliyungo/sts"
)

const (
	defaultPolicy             = `{"Statement":[{"Action":["oss.PutObject"],"Effect":"Allow","Resource":["*"]}],"Version":"1"}` // nolint
	dateLayout                = "20060102"
	defaultSTSDurationSeconds = 3600
	defaultRoleSessionName    = "oss-sts"
)

type Config struct {
	Bucket             string `json:"bucket"`
	Endpoint           string `json:"endpoint"`
	AccessKeyID        string `json:"access_key_id"`
	AccessKeySecret    string `json:"access_key_secret"`
	RoleArn            string `json:"role_arn"`
	Policy             string `json:"policy"`
	CDNHost            string `json:"cdn_host"`
	RoleSessionName    string `json:"role_session_name"`
	STSDurationSeconds int    `json:"sts_duration_seconds"`
}

func NewClient(c *Config) (*Client, error) {
	if c.Bucket == "" {
		return nil, errors.New("empty buckets")
	}

	if c.Endpoint == "" {
		return nil, errors.New("empty endpoint")
	}

	if c.AccessKeyID == "" {
		return nil, errors.New("empty access_key_id")
	}

	if c.AccessKeySecret == "" {
		return nil, errors.New("empty access_key_secret")
	}

	if c.Policy == "" {
		c.Policy = defaultPolicy
	}

	if c.STSDurationSeconds <= 0 {
		c.STSDurationSeconds = defaultSTSDurationSeconds
	}

	if c.RoleSessionName == "" {
		c.RoleSessionName = defaultRoleSessionName
	}

	client, err := oss.New(c.Endpoint, c.AccessKeyID, c.AccessKeySecret)
	if err != nil {
		return nil, err
	}

	bucket, err := client.Bucket(c.Bucket)
	if err != nil {
		return nil, err
	}

	stsClient := sts.NewClient(c.AccessKeyID, c.AccessKeySecret)
	stsClient.SetTransport(Transport())

	return &Client{
		cfg:       c,
		Client:    client,
		bucket:    bucket,
		stsClient: stsClient,
	}, nil
}

type Client struct {
	cfg *Config
	*oss.Client
	bucket    *oss.Bucket
	stsClient *sts.STSClient
}

func (c *Client) Config() *Config {
	return c.cfg
}

func (c *Client) GetSTS() (*sts.AssumedRoleUserCredentials, error) {
	resp, err := c.stsClient.AssumeRole(sts.AssumeRoleRequest{
		RoleArn:         c.cfg.RoleArn,
		RoleSessionName: c.cfg.RoleSessionName,
		DurationSeconds: c.cfg.STSDurationSeconds,
		// Policy:          c.cfg.Policy,
	})
	if err != nil {
		return nil, err
	}
	return &resp.Credentials, nil
}

func (c *Client) Upload(reader io.Reader, opts ...Option) (string, string, error) {
	o := newOptions()
	for _, opt := range opts {
		opt(o)
	}

	objectKey := getObjectKey(o.fileName, o.ext)
	err := c.bucket.PutObject(objectKey, reader, o.callOpts...)
	if err != nil {
		return "", "", err
	}
	return path.Join(c.cfg.CDNHost, objectKey), "/" + objectKey, nil
}

func (c *Client) SignURL(method oss.HTTPMethod, expire time.Duration, opts ...Option) (string, string, error) {
	o := newOptions()
	for _, opt := range opts {
		opt(o)
	}

	objectKey := getObjectKey(o.fileName, o.ext)
	uploadURL, err := c.bucket.SignURL(objectKey, method, int64(expire.Seconds()), o.callOpts...)
	if err != nil {
		return "", "", err
	}
	return uploadURL, "/" + objectKey, nil
}

func getObjectKey(fileName, ext string) string {
	objectKey := fmt.Sprintf("%s/%s", time.Now().Format(dateLayout), fileName)
	if ext != "" {
		ext = strings.TrimPrefix(ext, ".")
		objectKey = objectKey + "." + ext
	}
	return objectKey
}
