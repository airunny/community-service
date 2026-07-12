package ilog

import (
	"bytes"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-kratos/kratos/v2/log"
)

const (
	logBufMax  = 1 << 21 // 1KB
	bodyBufMax = 1 << 20 // 1KB
)

var noLoggingPrefix = []string{
	"/healthz",
	"/metrics",
	"/q/swagger-ui",
	"/q/service",
	"/q/services",
}

func NoLoggingPrefix(in []string) {
	noLoggingPrefix = in
}

func noLogging(uri string) bool {
	for _, prefix := range noLoggingPrefix {
		if strings.HasPrefix(uri, prefix) {
			return true
		}
	}
	return false
}

type handler struct {
	handler     http.Handler
	logBufPool  sync.Pool
	bodyBufPool sync.Pool
}

func (h *handler) getBodyBuffer() *bytes.Buffer {
	return h.bodyBufPool.Get().(*bytes.Buffer)
}

func (h *handler) putBodyBuffer(buf *bytes.Buffer) {
	buf.Reset()
	h.bodyBufPool.Put(buf)
}

func (h *handler) getLogBuffer() *bytes.Buffer {
	return h.logBufPool.Get().(*bytes.Buffer)
}

func (h *handler) putLogBuffer(buf *bytes.Buffer) {
	buf.Reset()
	h.logBufPool.Put(buf)
}

func (h *handler) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	start := time.Now()

	// wrap req body
	reqBodyBuf := h.getBodyBuffer()
	defer h.putBodyBuffer(reqBodyBuf)
	reqBody := newLogReqBody(req.Body, reqBodyBuf, canRecordBody(req.Header))
	req.Body = reqBody

	// wrap ResponseWriter
	respBodyBuf := h.getBodyBuffer()
	defer h.putBodyBuffer(respBodyBuf)

	wrapResponse := newResponseWriter(w, respBodyBuf, true)
	h.handler.ServeHTTP(wrapResponse, req)

	if !noLogging(req.URL.RequestURI()) {
		logBuf := h.fmtLog(req, *req.URL, start, reqBody, wrapResponse)
		defer h.putLogBuffer(logBuf)

		log.Context(req.Context()).Infow(
			log.DefaultMessageKey, logBuf.String(),
			"duration", time.Since(start),
			"trace_id", w.Header().Get("X-Trace-Id"),
		)
	}
}

func (h *handler) fmtLog(req *http.Request, u url.URL, start time.Time, reqWriter Request, rspWriter Response) *bytes.Buffer {
	elapsed := time.Since(start)
	buf := h.getLogBuffer()

	// method
	buf.WriteString(req.Method)
	buf.WriteByte('\t')

	// uri
	buf.WriteString(u.RequestURI())
	buf.WriteByte('\t')

	// req header
	buf.WriteByte('{')
	buf.WriteString(fmtHeader("Content-Length", req.ContentLength))
	buf.WriteByte(',')
	buf.WriteString(fmtHeader("Host", req.Host))
	buf.WriteByte(',')
	buf.WriteString(fmtHeader("IP", req.RemoteAddr))
	kvs, sorter := sortedKeyValues(req.Header)
	for _, kv := range kvs {
		if len(kv.values) > 0 {
			buf.WriteByte(',')
			buf.WriteString(fmtHeader(http.CanonicalHeaderKey(kv.key), kv.values[0]))
		}
	}
	headerSorterPool.Put(sorter)
	buf.WriteByte('}')
	buf.WriteByte('\t')

	// req body
	reqBodySize := len(reqWriter.Body())
	if reqBodySize > 0 {
		if req.ContentLength != int64(reqBodySize) {
			buf.WriteString("{too large to display}")
		} else {
			buf.Write(reqWriter.Body())
		}
	} else {
		buf.WriteString("{no data}")
	}
	buf.WriteByte('\t')

	// status
	buf.WriteString(strconv.FormatInt(int64(rspWriter.StatusCode()), 10))
	buf.WriteByte('\t')

	// resp header
	buf.WriteByte('{')
	kvs, sorter = sortedKeyValues(rspWriter.Header())
	for i, kv := range kvs {
		if len(kv.values) > 0 {
			if i != 0 {
				buf.WriteByte(',')
			}
			buf.WriteString(fmtHeader(http.CanonicalHeaderKey(kv.key), kv.values[0]))
		}
	}
	headerSorterPool.Put(sorter)
	buf.WriteByte('}')
	buf.WriteByte('\t')

	// resp body
	respBodySize := len(rspWriter.Body())
	if respBodySize > 0 {
		if rspWriter.Size() != respBodySize {
			buf.WriteString("{too large to display}")
		} else {
			if rspWriter.Body()[respBodySize-1] == '\n' {
				buf.Write(rspWriter.Body()[:respBodySize-1])
			} else {
				buf.Write(rspWriter.Body())
			}
		}
	} else {
		buf.WriteString("{no data}")
	}
	buf.WriteByte('\t')

	// content-length
	buf.WriteString(strconv.FormatInt(int64(rspWriter.Size()), 10))
	buf.WriteByte('\t')

	// elapsed time
	buf.WriteString(strconv.FormatInt(int64(elapsed/time.Microsecond), 10))
	buf.WriteByte('\n')

	return buf
}

func fmtHeader(key string, value interface{}) string {
	return fmt.Sprintf(`"%v":"%v"`, key, value)
}

func canRecordBody(header http.Header) bool {
	ct := header.Get("Content-type")
	if i := strings.IndexByte(ct, ';'); i != -1 {
		ct = ct[:i]
	}
	switch ct {
	case "application/json":
		return true
	case "application/x-www-form-urlencoded":
		return true
	case "application/xml":
		return true
	case "text/plain":
		return true
	case "text/xml":
		return true
	default:
		return false
	}
}
