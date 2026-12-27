// Package httpx makes every external call. Any status other than 2xx is an error, temporary failures
// are retried, and errors never contain query strings, because those have API keys.
package httpx

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const maxBody = 256 << 20

// Client sends requests. The zero value works, without timeout and retries.
type Client struct {
	HTTP      http.Client
	UserAgent string
	Retry     int
	Wait      time.Duration // before the first retry, doubled each time
	MaxWait   time.Duration
}

// Request describes a call.
type Request struct {
	Method  string // GET when empty
	URL     string
	Query   map[string]string
	Headers map[string]string
	Body    any  // sent as JSON
	Secret  bool // the path is secret too, as in webhooks
}

// StatusError is a response with a status other than 2xx.
type StatusError struct {
	Code   int
	Target string
	Body   []byte
	// RetryAfter is how long the service wants to wait, when it tells.
	RetryAfter time.Duration
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("%s returned %d %s", e.Target, e.Code, http.StatusText(e.Code))
}

// IsStatus reports whether err is a StatusError with one of the codes.
func IsStatus(err error, codes ...int) bool {
	var status *StatusError
	if errors.As(err, &status) {
		for _, code := range codes {
			if status.Code == code {
				return true
			}
		}
	}
	return false
}

// New creates a client.
func New(timeout time.Duration, retry int, wait, maxWait time.Duration, userAgent string) *Client {
	return &Client{
		HTTP: http.Client{Timeout: timeout, CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return errors.New("too many redirects")
			}
			if req.URL.Host != via[0].URL.Host { // Go only removes the standard credential headers
				req.Header.Del("X-Api-Key")
				req.Header.Del("Trakt-Api-Key")
			}
			return nil
		}},
		Retry: retry, Wait: wait, MaxWait: maxWait, UserAgent: userAgent,
	}
}

// Do returns the headers and body of a 2xx response.
func (c *Client) Do(ctx context.Context, r Request) (http.Header, []byte, error) {
	target, err := url.Parse(r.URL)
	if err != nil || target.Host == "" {
		return nil, nil, errors.New("invalid URL, it must look like http://host:port/")
	}
	query := target.Query()
	for key, value := range r.Query {
		query.Set(key, value)
	}
	target.RawQuery = query.Encode()
	label := target.Scheme + "://" + target.Host
	if !r.Secret {
		label += target.Path
	}
	var payload []byte
	if r.Body != nil {
		if payload, err = json.Marshal(r.Body); err != nil {
			return nil, nil, err
		}
	}
	if r.Method == "" {
		r.Method = http.MethodGet
	}

	for attempt := 0; ; attempt++ {
		header, body, err := c.send(ctx, r, target.String(), label, payload)
		if err == nil || attempt >= c.Retry || !retryable(ctx, r.Method, err) {
			return header, body, err
		}
		wait := c.Wait << min(attempt, 10)
		if seconds, err := strconv.Atoi(header.Get("Retry-After")); err == nil {
			wait = max(wait, time.Duration(seconds)*time.Second) // some services answer 0
		}
		select {
		case <-ctx.Done():
			return nil, nil, ctx.Err()
		case <-time.After(min(wait, c.MaxWait)):
		}
	}
}

// retryable is careful with writes, because they may have worked even when the answer was lost.
func retryable(ctx context.Context, method string, err error) bool {
	if ctx.Err() != nil {
		return false
	}
	if IsStatus(err, http.StatusTooManyRequests) {
		return true
	}
	var status *StatusError
	isStatus := errors.As(err, &status)
	return method == http.MethodGet && (!isStatus || status.Code >= 500)
}

func (c *Client) send(ctx context.Context, r Request, target, label string, payload []byte) (http.Header, []byte, error) {
	req, err := http.NewRequestWithContext(ctx, r.Method, target, bytes.NewReader(payload))
	if err != nil {
		return nil, nil, fmt.Errorf("invalid request to %s", label)
	}
	req.Header.Set("User-Agent", c.UserAgent)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for key, value := range r.Headers {
		req.Header.Set(key, value)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err // url.Error prints the whole URL
		}
		return nil, nil, fmt.Errorf("calling %s: %w", label, err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	if err != nil {
		return nil, nil, fmt.Errorf("reading %s: %w", label, err)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		seconds, _ := strconv.Atoi(resp.Header.Get("Retry-After"))
		return resp.Header, nil, &StatusError{Code: resp.StatusCode, Target: label, Body: body, RetryAfter: time.Duration(seconds) * time.Second}
	}
	return resp.Header, body, nil
}

// JSON decodes the response into out.
func (c *Client) JSON(ctx context.Context, r Request, out any) (http.Header, error) {
	header, body, err := c.Do(ctx, r)
	if err != nil {
		return header, err
	}
	if err := json.Unmarshal(body, out); err != nil {
		host := ""
		if u, parseErr := url.Parse(r.URL); parseErr == nil {
			host = u.Host
		}
		if bytes.HasPrefix(bytes.TrimSpace(body), []byte("<")) {
			return header, fmt.Errorf("%s returned a web page instead of data, check the URL", host)
		}
		return header, fmt.Errorf("unexpected answer from %s: %w", host, err)
	}
	return header, nil
}
