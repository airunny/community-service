package ilog

import (
	"bytes"
	"io"
)

type Request interface {
	io.ReadCloser
	Body() []byte
}

type request struct {
	body       io.ReadCloser
	buf        *bytes.Buffer
	recordBody bool
}

func newLogReqBody(body io.ReadCloser, buf *bytes.Buffer, recordBody bool) Request {
	return &request{
		body:       body,
		buf:        buf,
		recordBody: recordBody,
	}
}

func (r *request) Read(p []byte) (n int, err error) {
	n, err = r.body.Read(p)
	if r.recordBody && n > 0 {
		bucket := r.buf.Cap() - r.buf.Len()
		if bucket > n {
			r.buf.Write(p[0:n])
		} else {
			r.buf.Write(p[0:bucket])
		}
	}
	return n, err
}

func (r *request) Close() error {
	return r.body.Close()
}

func (r *request) Body() []byte {
	return r.buf.Bytes()
}
