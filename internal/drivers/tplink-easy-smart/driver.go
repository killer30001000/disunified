// Package tplinkeasysmart is an unregistered, synthetic-only foundation
// for the TP-Link TL-SG108E(UN) V6.0. No target firmware is validated.
package tplinkeasysmart

import (
	"context"
	"errors"
	"net/netip"
	"net/url"

	"github.com/TechBlueprints/disunified/internal/devicemodel"
)

// Driver has no init registration. Service mode could start adoption even
// without any writable interface. See docs/marvelous/ARCHITECTURE.md.
type Driver struct{}

func (Driver) Name() string     { return "tplink-easy-smart" }
func (Driver) Describe() string { return "TP-Link Easy Smart, read-only synthetic loopback tests only" }

var errConfig = errors.New("expected a loopback mock origin and synthetic credentials only")

// Open accepts only an explicit numeric loopback origin with a port.
// No DNS, inherited options, SSH, probe, files or network I/O on open.
func (Driver) Open(ctx context.Context, cfg devicemodel.DriverConfig) (devicemodel.Device, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if cfg.SSH != "" || len(cfg.Options) != 0 || cfg.Username == "" || cfg.Password == "" {
		return nil, errConfig
	}
	u, err := url.Parse(cfg.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || cfg.URL != u.Scheme+"://"+u.Host {
		return nil, errConfig
	}
	target, err := netip.ParseAddrPort(u.Host)
	if err != nil || !target.Addr().IsLoopback() || target.Addr().Zone() != "" || target.Port() == 0 || target.String() != u.Host {
		return nil, errConfig
	}
	form := url.Values{"username": {cfg.Username}, "password": {cfg.Password}, "logon": {"Login"}}.Encode()
	lifetime, cancel := context.WithCancel(context.Background())
	return &device{client: newClient(*u, form), lifetime: lifetime, cancel: cancel, gate: make(chan struct{}, 1)}, nil
}

var (
	_ devicemodel.Driver  = Driver{}
	_ devicemodel.Device  = (*device)(nil)
	_ devicemodel.Capable = (*device)(nil)
)
