package tplinkeasysmart

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	loginPath      = "/logon.cgi"
	systemPath     = "/SystemInfoRpm.htm"
	portsPath      = "/PortSettingRpm.htm"
	maxPage        = 256 << 10
	requestTimeout = 3 * time.Second
)

var (
	errForbidden = errors.New("request outside read-only policy")
	errTransport = errors.New("HTTP transport failed")
	errStatus    = errors.New("unexpected HTTP status")
	errRedirect  = errors.New("HTTP redirect refused")
	errSize      = errors.New("response too large")
)

// A request has no caller-supplied headers, Host override or stream.
// Only the checked value below can be sent, with credentials added locally.
type request struct {
	method string
	target url.URL
	body   string
}

type client struct {
	origin    url.URL
	form      string
	transport *http.Transport
	session   session
}

func newClient(origin url.URL, form string) *client {
	return &client{
		origin: origin, form: form,
		transport: &http.Transport{
			// No proxy or pooled connection, TLS uses normal certificate verification.
			DisableKeepAlives:      true,
			DisableCompression:     true,
			MaxResponseHeaderBytes: 32 << 10,
			TLSHandshakeTimeout:    requestTimeout,
			ResponseHeaderTimeout:  requestTimeout,
		},
	}
}

func (c *client) target(path string) url.URL {
	return url.URL{Scheme: c.origin.Scheme, Host: c.origin.Host, Path: path}
}

// Compare the full URL value, including RawPath, ForceQuery, User and
// Opaque. Even a GET on a known page can change settings with parameters.
func (c *client) allowed(r request) bool {
	switch r.method {
	case http.MethodPost:
		return r.target == c.target(loginPath) && r.body != "" && r.body == c.form
	case http.MethodGet:
		return r.body == "" && (r.target == c.target(systemPath) || r.target == c.target(portsPath))
	}
	return false
}

// send is the only network boundary. A single RoundTrip cannot follow a
// redirect. Never return raw transport errors, headers or page text as errors.
func (c *client) send(ctx context.Context, r request) (string, error) {
	if !c.allowed(r) {
		return "", errForbidden
	}
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, r.method, r.target.String(), strings.NewReader(r.body))
	if err != nil {
		return "", errForbidden
	}
	login := r.method == http.MethodPost
	if login {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	} else {
		cookie := c.session.current()
		if cookie == nil {
			return "", errExpired
		}
		req.AddCookie(cookie)
	}
	resp, err := c.transport.RoundTrip(req)
	if err != nil {
		return "", transportError(ctx, err)
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode >= 300 && resp.StatusCode < 400:
		return "", errRedirect
	case resp.StatusCode == http.StatusUnauthorized && !login:
		return "", errExpired
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return "", errDenied
	case resp.StatusCode != http.StatusOK:
		return "", errStatus
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, maxPage+1))
	if err != nil {
		return "", transportError(ctx, err)
	}
	if len(b) > maxPage {
		return "", errSize
	}
	page := string(b)
	if login {
		return "", c.session.accept(resp.Header.Values("Set-Cookie"), page, c.origin.Scheme)
	}
	if page == expiredPage {
		return "", errExpired
	}
	if len(resp.Header.Values("Set-Cookie")) != 0 {
		return "", errFormat
	}
	return page, nil
}

func transportError(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return context.DeadlineExceeded
	}
	return errTransport
}
