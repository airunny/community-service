package oss

import (
	"crypto/tls"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"time"
)

func Transport() http.RoundTripper {
	t := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
			DualStack: true,
		}).DialContext,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true,
		},
	}

	handshakeTimeoutStr, ok := os.LookupEnv("TLSHandshakeTimeout")
	if ok {
		handshakeTimeout, err := strconv.Atoi(handshakeTimeoutStr)
		if err != nil {
			log.Printf("Get TLSHandshakeTimeout from env error: %v.", err)
		} else {
			t.TLSHandshakeTimeout = time.Duration(handshakeTimeout) * time.Second
		}
	}

	responseHeaderTimeoutStr, ok := os.LookupEnv("ResponseHeaderTimeout")
	if ok {
		responseHeaderTimeout, err := strconv.Atoi(responseHeaderTimeoutStr)
		if err != nil {
			log.Printf("Get ResponseHeaderTimeout from env error: %v.", err)
		} else {
			t.ResponseHeaderTimeout = time.Duration(responseHeaderTimeout) * time.Second
		}
	}

	expectContinueTimeoutStr, ok := os.LookupEnv("ExpectContinueTimeout")
	if ok {
		expectContinueTimeout, err := strconv.Atoi(expectContinueTimeoutStr)
		if err != nil {
			log.Printf("Get ExpectContinueTimeout from env error: %v.", err)
		} else {
			t.ExpectContinueTimeout = time.Duration(expectContinueTimeout) * time.Second
		}
	}

	idleConnTimeoutStr, ok := os.LookupEnv("IdleConnTimeout")
	if ok {
		idleConnTimeout, err := strconv.Atoi(idleConnTimeoutStr)
		if err != nil {
			log.Printf("Get IdleConnTimeout from env error: %v.", err)
		} else {
			t.IdleConnTimeout = time.Duration(idleConnTimeout) * time.Second
		}
	}
	return t
}
