package tplinkeasysmart

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

// Try mutations at the final send boundary with a valid synthetic session.
// Neither the approved server nor the second origin may see an extra call.
func TestDenyByDefault(t *testing.T) {
	m, other := newMock(t, nil), newMock(t, nil)
	d := openMock(t, m)
	if _, err := d.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	c := d.client
	deny := func(r request) {
		t.Helper()
		if _, err := c.send(t.Context(), r); err != errForbidden {
			t.Error("allowed forbidden request")
		}
	}
	for _, method := range []string{"", "HEAD", "PUT", "PATCH", "DELETE", "post", "get", "POST", "OPTIONS", "TRACE", "CONNECT"} {
		deny(request{method, c.target(portsPath), ""})
	}
	for _, path := range []string{
		"", "/", loginPath, "/Logout.htm", "/PortStatisticsRpm.htm", "/VlanPortBasicRpm.htm",
		"//SystemInfoRpm.htm", systemPath + "/", portsPath + "?x", portsPath + "/../" + portsPath, "/portsettingrpm.htm",
	} {
		deny(request{"GET", c.target(path), ""})
	}
	login := c.target(loginPath)
	deny(request{"POST", c.target(portsPath), c.form})
	deny(request{"POST", c.target(systemPath), c.form})
	deny(request{"GET", c.target(portsPath), "state=0"})
	for _, body := range []string{"", c.form + "&state=0", c.form + "&username=x", strings.Replace(c.form, "Login", "x", 1)} {
		deny(request{"POST", login, body})
	}
	for _, r := range []request{{"POST", login, c.form}, {"GET", c.target(portsPath), ""}, {"GET", c.target(systemPath), ""}} {
		for _, mutate := range []func(*url.URL){
			func(u *url.URL) { u.Host = other.Listener.Addr().String() },
			func(u *url.URL) { u.Scheme = "https" },
			func(u *url.URL) { u.User = url.User("synthetic") },
			func(u *url.URL) { u.RawQuery = "state=0" },
			func(u *url.URL) { u.ForceQuery = true },
			func(u *url.URL) { u.Fragment = "extra" },
			func(u *url.URL) { u.RawPath = "/%2f" },
			func(u *url.URL) { u.Opaque = "//example.net" },
		} {
			bad := r
			mutate(&bad.target)
			deny(bad)
		}
	}
	m.check(t, loginPath, systemPath, portsPath)
	other.check(t)
}

func TestRedirects(t *testing.T) {
	for _, step := range []int{1, 2} {
		for _, status := range []int{301, 302, 303, 307, 308} {
			other := newMock(t, nil)
			m := newMock(t, func(w http.ResponseWriter, r *http.Request, n int) bool {
				if n != step {
					return false
				}
				w.Header().Set("Location", other.URL+r.URL.Path)
				w.WriteHeader(status)
				return true
			})
			if s, err := openMock(t, m).Start(t.Context()); err != errRedirect || s != nil {
				t.Error("redirect accepted")
			}
			m.check(t, []string{loginPath, systemPath}[:step]...)
			other.check(t)
		}
	}
}

func TestResponseFaults(t *testing.T) {
	login, expired := fixture(t, "login"), fixture(t, "expired")
	for _, tc := range []struct {
		name         string
		step, status int
		body, cookie string
		want         error
	}{
		{"bad credentials", 1, 401, "", "", errDenied},
		{"denied markup", 1, 200, expired, "", errDenied},
		{"no cookie", 1, 200, login, "", errFormat},
		{"wrong cookie", 1, 200, login, "other=x; Path=/", errFormat},
		{"unverified success", 1, 200, "<html></html>", "H_P_SSID=x; Path=/", errFormat},
		{"domain", 1, 200, login, "H_P_SSID=x; Path=/; Domain=example.net", errFormat},
		{"secure over http", 1, 200, login, "H_P_SSID=x; Path=/; Secure", errFormat},
		{"wrong scope", 1, 200, login, "H_P_SSID=x; Path=/other", errFormat},
		{"expired", 1, 200, login, "H_P_SSID=x; Path=/; Max-Age=1", errExpired},
		{"invalid lifetime", 1, 200, login, "H_P_SSID=x; Path=/; Max-Age=999999", errFormat},
		{"read forbidden", 2, 403, "", "", errDenied},
		{"unexpected cookie", 2, 200, "", "H_P_SSID=x; Path=/", errFormat},
		{"bad system", 2, 200, "<script>throw 1</script>", "", errFormat},
		{"server", 2, 500, "", "", errStatus},
		{"partial", 2, 206, "", "", errStatus},
		{"bad ports", 3, 200, "<html>logon.cgi errType</html>", "", errFormat},
		{"large", 3, 200, strings.Repeat("X", maxPage+1), "", errSize},
		{"truncated", 3, 200, "short", "", errTransport},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := newMock(t, func(w http.ResponseWriter, r *http.Request, n int) bool {
				if n != tc.step {
					return false
				}
				if tc.cookie != "" {
					w.Header().Set("Set-Cookie", tc.cookie)
				}
				if tc.name == "truncated" {
					w.Header().Set("Content-Length", "100")
				}
				w.WriteHeader(tc.status)
				io.WriteString(w, tc.body)
				return true
			})
			if s, err := openMock(t, m).Start(t.Context()); s != nil || err != tc.want {
				t.Errorf("want %v, got %v", tc.want, err)
			}
			m.check(t, []string{loginPath, systemPath, portsPath}[:tc.step]...)
		})
	}
}

func TestTimeout(t *testing.T) {
	m := newMock(t, func(w http.ResponseWriter, r *http.Request, n int) bool {
		w.WriteHeader(200)
		w.(http.Flusher).Flush()
		select {
		case <-r.Context().Done():
		case <-time.After(5 * time.Second):
			t.Error("response not closed")
		}
		return true
	})
	ctx, cancel := context.WithTimeout(t.Context(), 250*time.Millisecond)
	defer cancel()
	if s, err := openMock(t, m).Start(ctx); s != nil || !errors.Is(err, context.DeadlineExceeded) {
		t.Error("timeout", err)
	}
	m.check(t, loginPath)
}

func TestRejectUntrustedTLS(t *testing.T) {
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("untrusted request reached handler") }))
	server.Config.ErrorLog = log.New(io.Discard, "", 0)
	server.StartTLS()
	defer server.Close()
	if s, err := openMock(t, &mock{Server: server}).Start(t.Context()); err != errTransport || s != nil {
		t.Fatal("untrusted TLS accepted")
	}
}

func TestSecretsStayPrivate(t *testing.T) {
	var buf bytes.Buffer
	old := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(old)
	m := newMock(t, func(w http.ResponseWriter, r *http.Request, n int) bool {
		if n != 2 {
			return false
		}
		fmt.Fprint(w, r.Header.Get("Cookie"), " synthetic+reader synthetic&= %")
		return true
	})
	d := openMock(t, m)
	s, err := d.Start(t.Context())
	if s != nil || err != errFormat || d.client.session.cookie != nil {
		t.Fatal("unexpected response handling")
	}
	if buf.Len() != 0 || strings.Contains(err.Error(), "synthetic") {
		t.Error("sensitive logging or error")
	}
}

func TestSessionScope(t *testing.T) {
	c := openMock(t, newMock(t, nil)).client
	read := request{method: http.MethodGet, target: c.target(systemPath)}
	if _, err := c.send(t.Context(), read); err != errExpired {
		t.Fatal("unauthenticated read")
	}
	valid := "H_P_SSID=synthetic; Path=/"
	if err := c.session.accept([]string{valid}, loginPage, "http"); err != nil || c.session.current() == nil || !c.session.expires.IsZero() {
		t.Fatal("assumed cookie lifetime")
	}
	if err := c.session.accept([]string{valid, valid}, loginPage, "http"); err != errFormat || c.session.current() != nil {
		t.Fatal("ambiguous session")
	}
}
