package ilog

import (
	"bytes"
	"net/http"
)

type Response interface {
	http.ResponseWriter
	StatusCode() int
	Size() int
	Body() []byte
}

type response struct {
	w          http.ResponseWriter
	status     int
	size       int
	buf        *bytes.Buffer
	recordBody bool
}

func newResponseWriter(w http.ResponseWriter, buf *bytes.Buffer, recordBody bool) Response {
	return &response{
		w:          w,
		buf:        buf,
		recordBody: recordBody,
		status:     http.StatusOK,
	}
}

func (c *response) StatusCode() int {
	return c.status
}

func (c *response) Size() int {
	return c.size
}

func (c *response) Header() http.Header {
	return c.w.Header()
}

func (c *response) Write(b []byte) (int, error) {
	if c.size <= 0 {
		c.recordBody = c.recordBody && canRecordBody(c.w.Header())
	}

	n := len(b)
	if c.recordBody && n > 0 {
		bucket := c.buf.Cap() - c.buf.Len()
		if bucket > n {
			c.buf.Write(b)
			c.size += n
		} else {
			c.buf.Write(b[:bucket])
			c.size += bucket
		}
	}
	return c.w.Write(b)
}

func (c *response) WriteHeader(code int) {
	c.status = code
	c.w.WriteHeader(code)
}

func (c *response) Body() []byte {
	return c.buf.Bytes()
}
