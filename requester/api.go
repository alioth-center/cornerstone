package requester

import (
	"context"
	"net/http"
)

type Client interface {
	DoRequest(request Request) (response *http.Response, err error)
	DoRawRequest(request *http.Request) (response *http.Response, err error)
	RawClient() *http.Client
}

type Request interface {
	Context(ctx context.Context) Request
	Method(method string) Request
	Data(data any) Request
	Query(key, value string) Request
	Header(key, value string) Request
	RequestURL(requestURL string) Request
	Build() (httpRequest *http.Request, err error)
}
