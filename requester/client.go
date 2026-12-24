package requester

import "net/http"

type client struct {
	rawClient *http.Client
}

func (c *client) DoRequest(request Request) (response *http.Response, err error) {
	httpRequest, buildErr := request.Build()
	if buildErr != nil {
		return nil, buildErr
	}

	return c.rawClient.Do(httpRequest)
}

func (c *client) DoRawRequest(request *http.Request) (response *http.Response, err error) {
	return c.rawClient.Do(request)
}

func (c *client) RawClient() *http.Client {
	return c.rawClient
}

func NewClient(rawClient http.Client, defaultTransport http.RoundTripper, trippers ...Tripper) Client {
	middlewares := MiddlewareChain(trippers)
	rawClient.Transport = middlewares.Build(defaultTransport)

	return &client{rawClient: &rawClient}
}
