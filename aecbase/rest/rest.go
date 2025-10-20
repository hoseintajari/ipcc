package rest

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"net/http"
	"strings"
)

type Request struct {
	method        string
	url           string
	body          any
	headers       map[string]string
	ctx           context.Context
	basicUsername string
	basicPassword string
}

func (r *Request) SetMethod(value string) *Request {
	r.method = value

	return r
}

func (r *Request) SetBasic(basicUsername, basicPassword string) *Request {
	r.basicPassword = basicPassword
	r.basicUsername = basicUsername

	return r
}

func (r *Request) SetContext(ctx context.Context) *Request {
	r.ctx = ctx

	return r
}

func (r *Request) SetURL(value string) *Request {
	r.url = value

	return r
}

func (r *Request) SetBody(value any) *Request {
	r.body = value

	return r
}

func (r *Request) SetHeader(keyValue ...string) *Request {
	if len(r.headers) == 0 {
		r.headers = make(map[string]string)
	}

	for i := 0; i < len(keyValue); i += 2 {
		r.headers[keyValue[i]] = keyValue[i+1]
	}

	return r
}

func (r *Request) Send() (res *http.Response, err error) {
	req, err := r.makeRequest()
	if err != nil {
		return
	}

	client := &http.Client{}

	if strings.Contains(r.url, "https") {
		trs := &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		}
		client = &http.Client{Transport: trs}
	}

	return client.Do(req)
}

func (r *Request) makeRequest() (req *http.Request, err error) {
	if r.ctx == nil {
		r.ctx = context.Background()
	}
	if r.body != nil {
		if b, ok := r.body.(*bytes.Buffer); ok {
			req, err = http.NewRequestWithContext(r.ctx, r.method, r.url, b)
		} else {
			var bodyBytes []byte

			bodyBytes, err = json.Marshal(r.body)
			if err != nil {
				return nil, err
			}

			bodyReader := bytes.NewReader(bodyBytes)
			req, err = http.NewRequestWithContext(r.ctx, r.method, r.url, bodyReader)

		}
	} else {
		req, err = http.NewRequestWithContext(r.ctx, r.method, r.url, nil)
	}

	if err != nil {
		return nil, err
	}

	if r.headers != nil {
		for key, value := range r.headers {
			req.Header.Set(key, value)
		}
	}

	if r.basicUsername != "" && r.basicPassword != "" {
		req.SetBasicAuth(r.basicUsername, r.basicPassword)
	}

	return req, nil
}
