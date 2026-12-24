package requester

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
)

type request struct {
	context context.Context
	method  string
	data    any
	query   url.Values
	header  http.Header
	url     string

	marshaler func(data any) (body *bytes.Buffer, err error)
}

func (r *request) Context(ctx context.Context) Request {
	r.context = ctx

	return r
}

func (r *request) Method(method string) Request {
	r.method = method

	return r
}

func (r *request) Data(data any) Request {
	r.data = data

	return r
}

func (r *request) Query(key, value string) Request {
	r.query.Add(key, value)

	return r
}

func (r *request) Header(key, value string) Request {
	r.header.Add(key, value)

	return r
}

func (r *request) RequestURL(requestURL string) Request {
	r.url = requestURL

	return r
}

func (r *request) Build() (httpRequest *http.Request, err error) {
	switch {
	case r.context == nil:
		return nil, ErrNilRequestContext
	case len(r.method) == 0:
		return nil, ErrNilRequestMethod
	case len(r.url) == 0:
		return nil, ErrNilRequestURL
	case r.marshaler == nil && r.data != nil:
		return nil, ErrNilDataMarshaler
	}

	requestURL, parseURLErr := url.Parse(r.url)
	if parseURLErr != nil {
		return nil, parseURLErr
	}
	requestURL.RawQuery = r.query.Encode()
	var body io.Reader
	if r.data != nil {
		marshalBytes, marshalErr := r.marshaler(r.data)
		if marshalErr != nil {
			return nil, marshalErr
		}

		body = marshalBytes
	}

	rawRequest, buildRequestErr := http.NewRequestWithContext(r.context, r.method, requestURL.String(), body)
	if buildRequestErr != nil {
		return nil, buildRequestErr
	}
	rawRequest.Header = r.header
	if len(rawRequest.Header.Get(HeaderUserAgent)) == 0 {
		rawRequest.Header.Add(HeaderUserAgent, CornerstoneClientUserAgent)
	}

	return rawRequest, nil
}

func NewRequest(marshaler func(data any) (body *bytes.Buffer, err error)) Request {
	return &request{
		query:     url.Values{},
		header:    http.Header{},
		marshaler: marshaler,
	}
}

func NewJsonRequest() Request {
	return NewRequest(jsonMarshaler)
}

func jsonMarshaler(data any) (body *bytes.Buffer, err error) {
	body = &bytes.Buffer{}
	err = json.NewEncoder(body).Encode(data)

	return body, err
}
