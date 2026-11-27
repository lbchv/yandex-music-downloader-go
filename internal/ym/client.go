package ym

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	DefaultBaseURL = "https://api.music.yandex.net"
	userAgent      = "Yandex-Music-API"
	musicClient    = "YandexMusicAndroid/24023621"
)

// Logger writes messages in the same shape as the Python version:
// 15:04:05 |LEVEL| yandex-music-downloader: message.
type Logger struct {
	out   io.Writer
	debug bool
	mu    sync.Mutex
}

func NewLogger(out io.Writer, debug bool) *Logger {
	return &Logger{out: out, debug: debug}
}

func (l *Logger) logf(level, format string, args ...any) {
	if l == nil || l.out == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	fmt.Fprintf(l.out, "%s |%s| yandex-music-downloader: %s\n",
		time.Now().Format("15:04:05"), level, fmt.Sprintf(format, args...))
}

func (l *Logger) Debugf(format string, args ...any) {
	if l != nil && l.debug {
		l.logf("DEBUG", format, args...)
	}
}

func (l *Logger) Errorf(format string, args ...any) {
	l.logf("ERROR", format, args...)
}

type Options struct {
	Timeout    time.Duration
	MaxTries   int
	RetryDelay time.Duration
	BaseURL    string
	Logger     *Logger
	HTTPClient *http.Client
}

type Client struct {
	token      string
	baseURL    string
	httpClient *http.Client
	timeout    time.Duration
	maxTries   int
	retryDelay time.Duration
	logger     *Logger
}

func NewClient(token string, opts Options) *Client {
	if opts.Timeout <= 0 {
		opts.Timeout = 20 * time.Second
	}
	if opts.BaseURL == "" {
		opts.BaseURL = DefaultBaseURL
	}
	opts.BaseURL = strings.TrimRight(opts.BaseURL, "/")

	httpClient := opts.HTTPClient
	if httpClient == nil {
		transport := &http.Transport{
			Proxy:                 http.ProxyFromEnvironment,
			DialContext:           (&net.Dialer{Timeout: opts.Timeout, KeepAlive: 30 * time.Second}).DialContext,
			TLSHandshakeTimeout:   opts.Timeout,
			ResponseHeaderTimeout: opts.Timeout,
			ExpectContinueTimeout: time.Second,
			MaxIdleConns:          100,
			IdleConnTimeout:       90 * time.Second,
		}
		httpClient = &http.Client{Transport: transport}
	}

	return &Client{
		token:      token,
		baseURL:    opts.BaseURL,
		httpClient: httpClient,
		timeout:    opts.Timeout,
		maxTries:   opts.MaxTries,
		retryDelay: opts.RetryDelay,
		logger:     opts.Logger,
	}
}

// BaseURL returns the API base URL used by the client.
func (c *Client) BaseURL() string { return c.baseURL }

// HTTPError is returned for non-2xx responses. 401/403 are final;
// every other status is retried, exactly like the Python version
// (where only UnauthorizedError escapes the retry wrapper).
type HTTPError struct {
	StatusCode int
	Message    string
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("%s (%d)", e.Message, e.StatusCode)
}

func (e *HTTPError) retryable() bool {
	return e.StatusCode != http.StatusUnauthorized && e.StatusCode != http.StatusForbidden
}

type idleTimeoutBody struct {
	rc      io.ReadCloser
	timer   *time.Timer
	timeout time.Duration
	cancel  context.CancelFunc
	once    sync.Once
}

func newIdleTimeoutBody(rc io.ReadCloser, timeout time.Duration, cancel context.CancelFunc) *idleTimeoutBody {
	b := &idleTimeoutBody{rc: rc, timeout: timeout, cancel: cancel}
	b.timer = time.AfterFunc(timeout, cancel)
	return b
}

func (b *idleTimeoutBody) Read(p []byte) (int, error) {
	b.timer.Reset(b.timeout)
	return b.rc.Read(p)
}

func (b *idleTimeoutBody) Close() error {
	b.timer.Stop()
	b.once.Do(b.cancel)
	return b.rc.Close()
}

// IsUnauthorized reports whether err is a 401/403 response.
func IsUnauthorized(err error) bool {
	var httpErr *HTTPError
	return errors.As(err, &httpErr) && !httpErr.retryable()
}

// doBytes executes an HTTP request and returns the response body for
// 2xx statuses. It retries network errors, timeouts, body read errors
// and every HTTP status except 401/403. MaxTries counts retries after
// the initial attempt; MaxTries == 0 means unlimited retries.
func (c *Client) doBytes(ctx context.Context, method, rawURL string, query, form url.Values, auth bool) ([]byte, error) {
	if query != nil {
		u, err := url.Parse(rawURL)
		if err != nil {
			return nil, err
		}
		u.RawQuery = query.Encode()
		rawURL = u.String()
	}

	var body []byte
	if form != nil {
		body = []byte(form.Encode())
	}

	retries := 0
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		attemptCtx, cancel := context.WithCancel(ctx)
		req, err := http.NewRequestWithContext(attemptCtx, method, rawURL, bytes.NewReader(body))
		if err != nil {
			cancel()
			return nil, err
		}
		req.Header.Set("User-Agent", userAgent)
		if auth {
			if c.token != "" {
				req.Header.Set("Authorization", "OAuth "+c.token)
			}
			req.Header.Set("X-Yandex-Music-Client", musicClient)
		}
		if form != nil {
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			cancel()
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			c.logger.Debugf("%s %s: %v", method, rawURL, err)
			if waitErr := c.waitRetry(ctx, &retries, err); waitErr != nil {
				return nil, waitErr
			}
			continue
		}

		idleBody := newIdleTimeoutBody(resp.Body, c.timeout, cancel)

		if resp.StatusCode >= http.StatusOK && resp.StatusCode <= 299 {
			data, readErr := io.ReadAll(idleBody)
			_ = idleBody.Close()
			if readErr == nil {
				return data, nil
			}
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			c.logger.Debugf("%s %s: body read failed: %v", method, rawURL, readErr)
			if waitErr := c.waitRetry(ctx, &retries, readErr); waitErr != nil {
				return nil, waitErr
			}
			continue
		}

		errBody, _ := io.ReadAll(io.LimitReader(idleBody, 64<<10))
		_ = idleBody.Close()
		httpErr := &HTTPError{StatusCode: resp.StatusCode, Message: parseErrorMessage(errBody)}
		if !httpErr.retryable() {
			return nil, httpErr
		}
		c.logger.Debugf("%s %s: HTTP %d: %s", method, rawURL, resp.StatusCode, httpErr.Message)
		if waitErr := c.waitRetry(ctx, &retries, httpErr); waitErr != nil {
			return nil, waitErr
		}
	}
}

func (c *Client) waitRetry(ctx context.Context, retries *int, cause error) error {
	if c.maxTries != 0 && *retries >= c.maxTries {
		return cause
	}
	*retries = *retries + 1
	if c.retryDelay > 0 {
		timer := time.NewTimer(c.retryDelay)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
		}
	}
	return nil
}

func parseErrorMessage(body []byte) string {
	var envelope struct {
		Error            json.RawMessage `json:"error"`
		ErrorDescription string          `json:"errorDescription"`
	}
	if err := json.Unmarshal(body, &envelope); err == nil {
		if len(envelope.Error) > 0 {
			var object struct {
				Name    string `json:"name"`
				Message string `json:"message"`
			}
			if err := json.Unmarshal(envelope.Error, &object); err == nil && object.Message != "" {
				return object.Message
			}
			var text string
			if err := json.Unmarshal(envelope.Error, &text); err == nil && text != "" {
				return text
			}
		}
		if envelope.ErrorDescription != "" {
			return envelope.ErrorDescription
		}
	}
	return "Unknown HTTPError"
}

type resultEnvelope struct {
	Result           json.RawMessage `json:"result"`
	Error            json.RawMessage `json:"error"`
	ErrorDescription string          `json:"errorDescription"`
}

func resultPayload(data []byte) (json.RawMessage, error) {
	var envelope resultEnvelope
	if err := json.Unmarshal(data, &envelope); err != nil {
		return nil, fmt.Errorf("invalid server response: %w", err)
	}
	raw := bytes.TrimSpace(envelope.Result)
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return nil, nil
	}
	return raw, nil
}

func getResult[T any](ctx context.Context, c *Client, method, path string, query, form url.Values, auth bool) (*T, error) {
	data, err := c.doBytes(ctx, method, c.baseURL+path, query, form, auth)
	if err != nil {
		return nil, err
	}
	raw, err := resultPayload(data)
	if err != nil {
		return nil, err
	}
	if raw == nil {
		return nil, nil
	}
	var value T
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil, fmt.Errorf("invalid result: %w", err)
	}
	return &value, nil
}
