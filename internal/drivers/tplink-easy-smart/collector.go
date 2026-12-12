package tplinkeasysmart

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/TechBlueprints/disunified/internal/devicemodel"
)

var (
	errClosed   = errors.New("collector closed")
	errIdentity = errors.New("device identity changed")
)

type device struct {
	client   *client
	lifetime context.Context
	cancel   context.CancelFunc
	gate     chan struct{} // protects the session, form and identity across entire polls
	mac      string
}

func (*device) Capabilities() devicemodel.Capabilities { return devicemodel.Capabilities{} }

func (d *device) Start(ctx context.Context) (*devicemodel.Snapshot, error) {
	return d.Collect(ctx)
}

func (d *device) Close() error {
	d.cancel()
	d.gate <- struct{}{}
	defer func() { <-d.gate }()
	d.client.transport.CloseIdleConnections()
	d.client.session = session{}
	d.client.form = ""
	d.mac = ""
	return nil
}

// Collect bounds the queue wait, login, both reads and any renewal together.
// Discard a partial poll and restart from the identity page on expiry.
func (d *device) Collect(ctx context.Context) (*devicemodel.Snapshot, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	stop := context.AfterFunc(d.lifetime, cancel)
	defer stop()
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case d.gate <- struct{}{}:
	}
	defer func() { <-d.gate }()
	if d.lifetime.Err() != nil {
		return nil, errClosed
	}
	c := d.client
	for attempt := 0; attempt < 2; attempt++ {
		newLogin := c.session.current() == nil
		if newLogin {
			if _, err := c.send(ctx, request{http.MethodPost, c.target(loginPath), c.form}); err != nil {
				return nil, err
			}
		}
		snap, err := d.sample(ctx)
		if err == nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			return snap, nil
		}
		if err != errExpired {
			// A new cookie is provisional until the first complete poll.
			if newLogin || err == errDenied || err == errIdentity || err == errUnsupported || err == errFormat {
				c.session = session{}
			}
			return nil, err
		}
		c.session = session{}
	}
	return nil, errExpired
}

func (d *device) sample(ctx context.Context) (*devicemodel.Snapshot, error) {
	c := d.client
	page, err := c.send(ctx, request{method: http.MethodGet, target: c.target(systemPath)})
	if err != nil {
		return nil, err
	}
	sys, err := parseSystem(page)
	if err != nil {
		return nil, err
	}
	if d.mac != "" && d.mac != sys.MAC {
		return nil, errIdentity
	}
	// Pin the first validated identity even across an interrupted initial
	// poll. A renewed session must never silently switch devices.
	d.mac = sys.MAC
	page, err = c.send(ctx, request{method: http.MethodGet, target: c.target(portsPath)})
	if err != nil {
		return nil, err
	}
	ports, err := parsePorts(page)
	if err != nil {
		return nil, err
	}
	return &devicemodel.Snapshot{System: sys, Ports: ports, TakenAt: time.Now()}, nil
}
