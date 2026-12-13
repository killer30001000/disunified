package tplinkeasysmart

import (
	"errors"
	"net/http"
	"net/url"
	"time"
)

// These exact markers belong only to our synthetic fixtures. A 200 or
// the presence of a cookie alone never proves a successful login.
const (
	loginPage = `<!-- synthetic -->
<script>var logonInfo = "synthetic-ok";</script>
`
	expiredPage = `<!-- synthetic -->
<form action="/logon.cgi"><script>var errType = "synthetic-expired";</script></form>
`
)

var (
	errDenied  = errors.New("authentication denied")
	errExpired = errors.New("session expired")
)

// Only the form field names and declared action were observed. Keep the
// mock encoding and submit value with the mock cookie and marker policy.
func syntheticForm(username, password string) string {
	return url.Values{"username": {username}, "password": {password}, "logon": {"Login"}}.Encode()
}

// Single-origin, single-cookie store, owned by the serialized poll.
// Never assume the reference firmware's reported lifetime.
type session struct {
	cookie  *http.Cookie
	expires time.Time
}

func (s *session) current() *http.Cookie {
	if !s.expires.IsZero() && !time.Now().Before(s.expires) {
		*s = session{}
	}
	return s.cookie
}

func (s *session) accept(headers []string, page, scheme string) error {
	*s = session{}
	if page == expiredPage {
		return errDenied
	}
	if page != loginPage || len(headers) != 1 {
		return errFormat
	}
	c, err := http.ParseSetCookie(headers[0])
	if err != nil || c.Name != "H_P_SSID" || c.Value == "" || c.Domain != "" || c.Path != "/" ||
		len(c.Unparsed) != 0 || c.MaxAge < 0 || (c.Secure && scheme != "https") || c.Valid() != nil {
		return errFormat
	}
	expires := c.Expires
	if c.MaxAge > 0 {
		if c.MaxAge > 86400 {
			return errFormat
		}
		expires = time.Now().Add(time.Duration(c.MaxAge) * time.Second)
	}
	if !expires.IsZero() {
		// Renew just before known expiry, allowing for time spent on the wire.
		s.expires = expires.Add(-requestTimeout)
		if !time.Now().Before(s.expires) {
			return errExpired
		}
	}
	s.cookie = &http.Cookie{Name: c.Name, Value: c.Value}
	return nil
}
