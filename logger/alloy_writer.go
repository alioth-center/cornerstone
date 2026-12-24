package logger

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/alioth-center/cornerstone/utils/values"
)

type alloyWriter struct {
	endpoint   string
	client     *http.Client
	logBuffer  chan *bytes.Buffer
	closeChan  chan struct{}
	closed     atomic.Bool
	closeHold  sync.WaitGroup
	headers    map[string]string
	timeout    time.Duration
	dropCount  atomic.Int64
	sendErrCnt atomic.Int64
}

func (w *alloyWriter) WriteLog(content *bytes.Buffer) {
	if !w.closed.Load() {
		select {
		case w.logBuffer <- content:
		default:
			// count dropped logs and print warning with exponential backoff
			count := w.dropCount.Add(1)
			// print on powers of 2: 1, 2, 4, 8, 16, 32, 64, 128, 256, 512, 1024...
			if count&(count-1) == 0 {
				_, _ = fmt.Fprintf(os.Stderr, "[logger] buffer full, dropped %d log(s), latest size: %d bytes\n", count, content.Len())
			}
		}

		return
	}

	_, _ = fmt.Fprintf(os.Stderr, "[logger] writer closed, dropped log content: %s\n", content.String())
}

func (w *alloyWriter) Close() error {
	w.closed.Store(true)
	w.closeChan <- struct{}{}
	close(w.logBuffer)

	w.closeHold.Wait()
	close(w.closeChan)

	return nil
}

func (w *alloyWriter) serve() {
	w.closeHold.Add(1)
	defer w.closeHold.Done()

	for {
		select {
		case content := <-w.logBuffer:
			w.send(content)
		case <-w.closeChan:
			for content := range w.logBuffer {
				w.send(content)
			}

			return
		}
	}
}

func (w *alloyWriter) send(content *bytes.Buffer) {
	if content == nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), w.timeout)
	defer cancel()

	req, createErr := http.NewRequestWithContext(ctx, "POST", w.endpoint, content)
	if createErr != nil {
		w.printSendErr("create request error", createErr, content.Len())

		return
	}

	for key, value := range w.headers {
		req.Header.Set(key, value)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, respErr := w.client.Do(req)
	if respErr != nil {
		w.printSendErr("send log error", respErr, content.Len())

		return
	}
	defer values.CloseResponseBody(resp)

	if resp.StatusCode >= 400 {
		w.printSendErr(fmt.Sprintf("send log failed with status: %d", resp.StatusCode), nil, content.Len())
	}
}

// printSendErr prints send errors with exponential backoff to reduce log spam
func (w *alloyWriter) printSendErr(msg string, err error, size int) {
	count := w.sendErrCnt.Add(1)
	// print on powers of 2: 1, 2, 4, 8, 16, 32...
	if count&(count-1) == 0 {
		if err != nil {
			_, _ = fmt.Fprintf(os.Stderr, "[logger] %s: %s, dropped count: %d, size: %d bytes\n", msg, err, count, size)
		} else {
			_, _ = fmt.Fprintf(os.Stderr, "[logger] %s, dropped count: %d, size: %d bytes\n", msg, count, size)
		}
	}
}

type AlloyWriterConfig struct {
	Endpoint    string
	Client      *http.Client
	Timeout     time.Duration
	BearerToken string
	Username    string
	Password    string
	Headers     map[string]string
}

func NewAlloyWriter(config *AlloyWriterConfig) LogWriter {
	if config == nil || config.Endpoint == "" {
		panic("alloy writer config or endpoint cannot be empty")
	}

	timeout := config.Timeout
	if timeout == 0 {
		timeout = 5 * time.Second
	}

	client := config.Client
	if client == nil {
		client = &http.Client{Timeout: timeout}
	}

	headers := config.Headers
	if headers == nil {
		headers = make(map[string]string)
	}

	if config.BearerToken != "" {
		headers["Authorization"] = "Bearer " + config.BearerToken
	} else if config.Username != "" && config.Password != "" {
		headers["Authorization"] = "Basic " + base64.StdEncoding.EncodeToString([]byte(config.Username+":"+config.Password))
	}

	writer := &alloyWriter{
		endpoint:  config.Endpoint,
		client:    client,
		logBuffer: make(chan *bytes.Buffer, 4096),
		closeChan: make(chan struct{}, 1),
		closed:    atomic.Bool{},
		closeHold: sync.WaitGroup{},
		headers:   headers,
		timeout:   timeout,
	}

	go writer.serve()

	return writer
}
