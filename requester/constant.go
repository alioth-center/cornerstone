package requester

import "errors"

var (
	ErrNilRequestContext = errors.New("nil request context")
	ErrNilRequestMethod  = errors.New("nil request method")
	ErrNilRequestURL     = errors.New("nil request url")
	ErrNilDataMarshaler  = errors.New("nil request data marshaler")
)

const (
	HeaderUserAgent = "User-Agent"

	CornerstoneClientUserAgent = "CornerstoneClient/v1.0.0"
)
