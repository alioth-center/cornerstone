package requester

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	srvlog "github.com/alioth-center/cornerstone/logger/service"
	"github.com/alioth-center/cornerstone/trace"
	"github.com/alioth-center/cornerstone/utils/values"
)

const (
	HttpLoggingLimit    = 1024 * 1024
	LabelKeyHttpMethod  = "method"
	LabelKeyHttpPath    = "path"
	LabelKeyHttpStatus  = "status"
	LabelKeyHttpLatency = "latency"
)

var ErrNilResponse = errors.New("nil response")

type TripperFunc func(req *http.Request) (*http.Response, error)

func (t TripperFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return t(r)
}

type Tripper func(next http.RoundTripper) http.RoundTripper

type MiddlewareChain []Tripper

func (m MiddlewareChain) Use(tripper ...Tripper) MiddlewareChain {
	return append(m, tripper...)
}

func (m MiddlewareChain) Build(defaultTransport http.RoundTripper) http.RoundTripper {
	transport := defaultTransport

	for i := len(m) - 1; i >= 0; i-- {
		transport = m[i](transport)
	}

	return transport
}

func NewLoggingMiddleware(logger srvlog.ServiceLogger) Tripper {
	return func(next http.RoundTripper) http.RoundTripper {
		return TripperFunc(func(req *http.Request) (*http.Response, error) {
			ctx := trace.DefaultTracer().Trace(req.Context())
			requestContent := &bytes.Buffer{}
			if req.Body != nil {
				content, truncated := values.ReadBufferLimit(req.Body, HttpLoggingLimit)
				if truncated {
					content = bytes.NewBufferString("too large to display")
				}
				req.Body = io.NopCloser(content)
				requestContent = content
			}
			logger.Info(srvlog.NewField(ctx).Messagef("executing http request").Data(requestContent.String()).Labels(LabelKeyHttpMethod, req.Method).Labels(LabelKeyHttpPath, req.URL.String()))
			requestedAt := time.Now()

			resp, execErr := next.RoundTrip(req)
			switch {
			case execErr != nil:
				logger.Warn(srvlog.NewField(ctx).Messagef("execute http request failed").Data(execErr.Error()).Labels(LabelKeyHttpLatency, time.Since(requestedAt).String()))

				return nil, execErr
			case resp == nil:
				logger.Warn(srvlog.NewField(ctx).Messagef("execute http request failed").Data(ErrNilResponse.Error()).Labels(LabelKeyHttpLatency, time.Since(requestedAt).String()))

				return nil, ErrNilResponse
			case resp.Body == nil:
				logger.Info(srvlog.NewField(ctx).Messagef("http request executed").Labels(LabelKeyHttpStatus, strconv.Itoa(resp.StatusCode)).Labels(LabelKeyHttpLatency, time.Since(requestedAt).String()))

				return resp, nil
			default:
				responseContent, truncated := values.ReadBufferLimit(resp.Body, HttpLoggingLimit)
				if truncated {
					responseContent = bytes.NewBufferString("too large to display")
				}
				resp.Body = io.NopCloser(responseContent)
				logger.Info(srvlog.NewField(ctx).Messagef("http request executed").Data(responseContent.String()).Labels(LabelKeyHttpStatus, strconv.Itoa(resp.StatusCode)).Labels(LabelKeyHttpLatency, time.Since(requestedAt).String()))

				return resp, execErr
			}
		})
	}
}

func NewTraceMiddleware(tracer trace.Tracer) Tripper {
	return func(next http.RoundTripper) http.RoundTripper {
		return TripperFunc(func(req *http.Request) (*http.Response, error) {
			if background, traced := tracer.GetTrace(req.Context()); traced {
				req.Header.Add(trace.HttpRequestHeaderTraceID, background.TraceID)
			}

			return next.RoundTrip(req)
		})
	}
}
