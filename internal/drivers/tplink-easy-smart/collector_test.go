package tplinkeasysmart

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// All HTTP responses, session IDs and credentials are synthetic. Record
// only path names after checking every wire request, including retries.
type mock struct {
	*httptest.Server
	mu     sync.Mutex
	trace  []string
	logins int
}

type fault func(http.ResponseWriter, *http.Request, int) bool

func newMock(t *testing.T, override fault) *mock {
	t.Helper()
	pages := map[string]string{
		"/logon.cgi":          fixture(t, "login"),
		"/SystemInfoRpm.htm":  fixture(t, "system"),
		"/PortSettingRpm.htm": fixture(t, "ports"),
	}
	m := &mock{}
	m.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		m.mu.Lock()
		defer m.mu.Unlock()
		m.trace = append(m.trace, r.URL.Path)
		body, err := io.ReadAll(r.Body)
		page, ok := pages[r.URL.Path]
		if err != nil || !ok || r.RequestURI != r.URL.Path || r.Header.Get("Authorization") != "" || r.Referer() != "" {
			t.Error("unexpected request")
			w.WriteHeader(400)
			return
		}
		if r.URL.Path == "/logon.cgi" {
			m.logins++
			if r.Method != "POST" || r.Header.Get("Content-Type") != "application/x-www-form-urlencoded" ||
				string(body) != "logon=Login&password=synthetic%26%3D+%25&username=synthetic%2Breader" ||
				len(r.Header.Values("Cookie")) != 0 {
				t.Error("unexpected login request")
			}
		} else if r.Method != "GET" || len(body) != 0 || len(r.Header.Values("Cookie")) != 1 || r.Header.Get("Cookie") != fmt.Sprintf("H_P_SSID=synthetic-%d", m.logins) {
			t.Error("unexpected read request")
		}
		if override != nil && override(w, r, len(m.trace)) {
			return
		}
		if r.URL.Path == "/logon.cgi" {
			w.Header().Set("Set-Cookie", fmt.Sprintf("H_P_SSID=synthetic-%d; Path=/; HttpOnly; Max-Age=60", m.logins))
		}
		io.WriteString(w, page)
	}))
	t.Cleanup(m.Close)
	return m
}

func (m *mock) check(t *testing.T, want ...string) {
	t.Helper()
	m.mu.Lock()
	defer m.mu.Unlock()
	if !slices.Equal(m.trace, want) {
		t.Errorf("wrong request sequence (%d calls, want %d)", len(m.trace), len(want))
	}
}

func openMock(t *testing.T, m *mock) *device {
	t.Helper()
	d, err := (Driver{}).Open(t.Context(), config(m.URL))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	return d.(*device)
}

func TestSyntheticPoll(t *testing.T) {
	m := newMock(t, nil)
	d := openMock(t, m)
	first, err := d.Start(t.Context())
	if err != nil || first.TakenAt.IsZero() || len(first.Ports) != 8 {
		t.Fatal("startup", err)
	}
	first.Ports[0].Index = 9
	first.System.MAC = ""
	second, err := d.Collect(t.Context())
	if err != nil || second.System.MAC == "" || second.Ports[0].Index != 1 {
		t.Fatal("snapshot reuse", err)
	}
	d.client.session.expires = time.Now().Add(-time.Second)
	if _, err := d.Collect(t.Context()); err != nil {
		t.Fatal(err)
	}
	m.check(t, loginPath, systemPath, portsPath, systemPath, portsPath, loginPath, systemPath, portsPath)
	if d.Close() != nil || d.client.session.cookie != nil || d.client.form != "" {
		t.Fatal("cleanup")
	}
	if snap, err := d.Collect(t.Context()); snap != nil || err == nil {
		t.Fatal("collection after close")
	}
}

func TestRenewal(t *testing.T) {
	expired := fixture(t, "expired")
	for _, repeat := range []bool{false, true} {
		m := newMock(t, func(w http.ResponseWriter, r *http.Request, n int) bool {
			if n == 3 {
				io.WriteString(w, expired)
				return true
			}
			if repeat && n == 5 {
				w.WriteHeader(401)
				return true
			}
			return false
		})
		d := openMock(t, m)
		snap, err := d.Start(t.Context())
		if repeat {
			if err != errExpired || snap != nil || d.client.session.cookie != nil {
				t.Fatal("unbounded retry or retained partial result")
			}
			m.check(t, loginPath, systemPath, portsPath, loginPath, systemPath)
		} else {
			if err != nil || snap == nil {
				t.Fatal("failed renewal", err)
			}
			m.check(t, loginPath, systemPath, portsPath, loginPath, systemPath, portsPath)
		}
	}
}

func TestIdentityChange(t *testing.T) {
	changed := strings.Replace(fixture(t, "system"), ":08", ":09", 1)
	m := newMock(t, func(w http.ResponseWriter, r *http.Request, n int) bool {
		if n == 4 {
			io.WriteString(w, changed)
			return true
		}
		return false
	})
	d := openMock(t, m)
	if _, err := d.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	if snap, err := d.Collect(t.Context()); snap != nil || err != errIdentity {
		t.Fatal("replacement accepted")
	}
	m.check(t, loginPath, systemPath, portsPath, systemPath)
}

func TestConcurrentPolls(t *testing.T) {
	m := newMock(t, nil)
	d := openMock(t, m)
	var wg sync.WaitGroup
	want := []string{loginPath}
	for range 16 {
		want = append(want, systemPath, portsPath)
		wg.Go(func() {
			if s, err := d.Collect(t.Context()); err != nil || len(s.Ports) != 8 {
				t.Error("concurrent poll", err)
			}
		})
	}
	wg.Wait()
	m.check(t, want...)
}

func TestCloseCancelsActiveAndQueued(t *testing.T) {
	active, done := make(chan struct{}), make(chan struct{})
	m := newMock(t, func(w http.ResponseWriter, r *http.Request, n int) bool {
		close(active)
		select {
		case <-r.Context().Done():
		case <-time.After(5 * time.Second):
			t.Error("connection still open")
		}
		close(done)
		return true
	})
	d := openMock(t, m)
	result := make(chan error, 1)
	go func() { _, err := d.Collect(t.Context()); result <- err }()
	select {
	case <-active:
	case <-time.After(5 * time.Second):
		t.Fatal("no request")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer cancel()
	if _, err := d.Collect(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("queue timeout", err)
	}
	d.Close()
	if err := <-result; !errors.Is(err, context.Canceled) {
		t.Error("active request not canceled", err)
	}
	<-done
	m.check(t, loginPath)
}

func TestIdentityAcrossRenewal(t *testing.T) {
	changed := strings.Replace(fixture(t, "system"), ":08", ":09", 1)
	m := newMock(t, func(w http.ResponseWriter, r *http.Request, n int) bool {
		switch n {
		case 3:
			w.WriteHeader(http.StatusUnauthorized)
		case 5:
			io.WriteString(w, changed)
		default:
			return false
		}
		return true
	})
	if snap, err := openMock(t, m).Start(t.Context()); err != errIdentity || snap != nil {
		t.Fatal("identity changed during re-login")
	}
	m.check(t, loginPath, systemPath, portsPath, loginPath, systemPath)
}

func TestSyntheticSessionCannotSelectFirmware(t *testing.T) {
	system, _ := reconstructed(t)
	m := newMock(t, func(w http.ResponseWriter, r *http.Request, _ int) bool {
		if r.URL.Path != systemPath {
			return false
		}
		io.WriteString(w, system)
		return true
	})
	d := openMock(t, m)
	if snap, err := d.Start(t.Context()); err != errFormat || snap != nil || d.client.session.current() != nil {
		t.Fatal("mixed protocol accepted")
	}
	m.check(t, loginPath, systemPath)
}
