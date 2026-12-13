package tplinkeasysmart

import (
	"net"
	"regexp"
	"strings"
)

// replay accepts isolated declarations only. It has no transport, login,
// session or Device methods. Use one instance per sequential fixture series.
type replay struct{ mac [6]byte }

type observation struct {
	Model, Firmware string
	Ports           [portCount]portObservation
	Statistics, PoE string
}

type portObservation struct {
	Index int
	// At least one decoded field relies on a label without a live comparison.
	UsesStaticLabels           bool
	Enabled, Up, AutoNeg       bool
	MaxMbps                    int
	Configured                 *linkMode `json:",omitempty"`
	Negotiated                 *linkMode `json:",omitempty"`
	FlowConfigured, FlowActual bool
}

type linkMode struct {
	Mbps       int
	FullDuplex bool
}

// Provisional spelling, encoding and punctuation. Restrict strings to
// printable ASCII without quotes, escapes or markup. Anchor the whole
// declaration so no unknown key, second assignment or call can hide in it.
const (
	maxDeclaration = 4096
	modelV6        = "TL-SG108E(UN) V6.0"
	build71093     = "1.0.0 Build 20250710 Rel.71093"
	singleton      = `\s*:\s*\[\s*"([^"\\<>\x00-\x1f\x7f-\x{10ffff}]{0,255})"\s*\]\s*`
	// Canonical decimal integers only. Keep the opaque trunk slots as text.
	integer   = `(?:0|[1-9][0-9]{0,8})`
	ten       = `\s*:\s*\[\s*(` + integer + `(?:\s*,\s*` + integer + `){7})\s*,\s*0\s*,\s*0\s*\]\s*`
	endObject = `\}\s*;\s*$`
)

var (
	infoV6 = regexp.MustCompile(`^\s*var\s+info_ds\s*=\s*\{\s*descriStr` + singleton +
		`,\s*macStr` + singleton + `,\s*ipStr` + singleton + `,\s*netmaskStr` + singleton +
		`,\s*gatewayStr` + singleton + `,\s*firmwareStr` + singleton + `,\s*hardwareStr` + singleton + endObject)
	panelV6 = regexp.MustCompile(`^\s*var\s+max_port_num\s*=\s*8\s*;\s*var\s+all_info\s*=\s*\{\s*state` + ten +
		`,\s*trunk_info` + ten + `,\s*spd_cfg` + ten + `,\s*spd_act` + ten +
		`,\s*fc_cfg` + ten + `,\s*fc_act` + ten + endObject)
)

func (r *replay) collect(system, panel string) (*observation, error) {
	if len(system) > maxDeclaration || len(panel) > maxDeclaration {
		return nil, errFormat
	}
	m := infoV6.FindStringSubmatch(system)
	if m == nil {
		return nil, errFormat
	}
	if m[6] != build71093 || m[7] != modelV6 {
		return nil, errUnsupported
	}
	mac, err := net.ParseMAC(m[2])
	if err != nil || len(mac) != 6 || mac[0]&1 != 0 || [6]byte(mac) == [6]byte{} {
		return nil, errFormat
	}
	if r.mac != [6]byte{} && r.mac != [6]byte(mac) {
		return nil, errIdentity
	}
	r.mac = [6]byte(mac)

	fields := panelV6.FindStringSubmatch(panel)
	if fields == nil {
		return nil, errFormat
	}
	// The two observed zeros in every suffix are checked by the grammar.
	// Skip nested trunk_info (2) entirely. No LAG semantics are established.
	slots := func(n int) []string {
		a := strings.Split(fields[n], ",")
		for i := range a {
			a[i] = strings.TrimSpace(a[i])
		}
		return a
	}
	state, cfg, act, fc, fa := slots(1), slots(3), slots(4), slots(5), slots(6)
	out := &observation{Model: modelV6, Firmware: build71093, Statistics: "unavailable", PoE: "unsupported"}
	for i := range out.Ports {
		p, err := decodePort(i+1, state[i], cfg[i], act[i], fc[i], fa[i])
		if err != nil {
			return nil, err
		}
		out.Ports[i] = p
	}
	return out, nil
}

// M2.2 matched enabled, Auto, actual 0/5/6 and flow Off. Disabled,
// fixed modes, actual 2–4 and flow On rely on static UI labels only.
// The maximum is a model specification, never a negotiated rate.
func decodePort(index int, state, cfg, act, fc, fa string) (portObservation, error) {
	for _, bit := range []string{state, fc, fa} {
		if bit != "0" && bit != "1" {
			return portObservation{}, errFormat
		}
	}
	p := portObservation{Index: index, Enabled: state == "1", Up: act != "0", AutoNeg: cfg == "1", MaxMbps: 1000,
		FlowConfigured: fc == "1", FlowActual: fa == "1"}
	p.UsesStaticLabels = !p.Enabled || !p.AutoNeg || p.FlowConfigured || p.FlowActual ||
		(p.Up && act != "5" && act != "6")
	if !p.AutoNeg {
		rate, full := speed(cfg)
		if rate == 0 {
			return portObservation{}, errFormat
		}
		p.Configured = &linkMode{rate, full}
	}
	if p.Up {
		rate, full := speed(act)
		if rate == 0 || !p.Enabled {
			return portObservation{}, errFormat
		}
		p.Negotiated = &linkMode{rate, full}
	}
	return p, nil
}
