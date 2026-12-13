package tplinkeasysmart

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func reconstructed(t *testing.T) (string, string) {
	t.Helper()
	read := func(name string) string {
		b, err := os.ReadFile("testdata/reconstructed-v6-71093/" + name + ".txt")
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	return read("system"), read("ports")
}

func TestReconstructedObservation(t *testing.T) {
	s, p := reconstructed(t)
	var r replay
	a, err := r.collect(s, p)
	if err != nil || len(a.Ports) != 8 {
		t.Fatal("panel", err)
	}
	for i, x := range a.Ports {
		want := []int{0, 100, 1000, 0, 1000, 100, 0, 0}[i]
		if x.UsesStaticLabels || x.Index != i+1 || !x.Enabled || !x.AutoNeg || x.Configured != nil || x.MaxMbps != 1000 || x.Up != (want != 0) || x.FlowConfigured || x.FlowActual {
			t.Fatal("port mapping", i)
		}
		if want == 0 && x.Negotiated != nil || want != 0 && (x.Negotiated == nil || x.Negotiated.Mbps != want || !x.Negotiated.FullDuplex) {
			t.Fatal("actual mode", i)
		}
	}
	b, err := json.Marshal(a)
	if err != nil || a.Statistics != "unavailable" || a.PoE != "unsupported" || !strings.Contains(string(b), `"FlowActual":false`) {
		t.Fatal("availability")
	}
	for _, key := range []string{"sample", "192.0.", "02:00:", "Counters", "CPU", "Memory", "Uptime", "RxPackets", "TxPackets", "trunk"} {
		if strings.Contains(string(b), key) {
			t.Error("unexpected output field")
		}
	}
	if out, err := r.collect(strings.Replace(s, ":08", ":09", 1), p); out != nil || err != errIdentity {
		t.Fatal("identity")
	}
	if _, err := r.collect(s, p); err != nil {
		t.Fatal(err)
	}
	if _, err := parseSystem(s); err == nil {
		t.Fatal("mock accepted reconstruction")
	}
	if _, err := parsePorts(p); err == nil {
		t.Fatal("mock accepted reconstruction")
	}
}

func TestStaticLabels(t *testing.T) {
	s, p := reconstructed(t)
	for _, tc := range []struct {
		code string
		rate int
		full bool
	}{{"2", 10, false}, {"3", 10, true}, {"4", 100, false}, {"5", 100, true}, {"6", 1000, true}} {
		q := strings.Replace(p, "spd_act: [0", "spd_act: ["+tc.code, 1)
		q = strings.Replace(q, "spd_cfg: [1", "spd_cfg: ["+tc.code, 1)
		q = strings.Replace(q, "fc_cfg: [0", "fc_cfg: [1", 1)
		a, err := new(replay).collect(s, q)
		if err != nil {
			t.Fatal(err)
		}
		x := a.Ports[0]
		if !x.UsesStaticLabels || x.AutoNeg || !x.Up || !x.FlowConfigured || x.FlowActual || x.Configured == nil || x.Negotiated == nil || *x.Configured != (linkMode{tc.rate, tc.full}) || *x.Negotiated != *x.Configured {
			t.Error(tc.code)
		}
	}
	q := strings.Replace(p, "state: [1", "state: [0", 1)
	q = strings.Replace(q, "fc_act: [0", "fc_act: [1", 1)
	a, err := new(replay).collect(s, q)
	if err != nil || a.Ports[0].Enabled || !a.Ports[0].FlowActual || a.Ports[0].FlowConfigured {
		t.Fatal("UI labels")
	}
}

func TestRejectReconstruction(t *testing.T) {
	s, p := reconstructed(t)
	reject := func(sys, ports string, want error) {
		t.Helper()
		if a, err := new(replay).collect(sys, ports); a != nil || err != want {
			t.Error("expected redacted category", want)
		}
	}
	for _, k := range []string{"descriStr", "macStr", "ipStr", "netmaskStr", "gatewayStr", "firmwareStr", "hardwareStr"} {
		reject(strings.Replace(s, k, "unknown", 1), p, errFormat)
	}
	for _, pair := range [][2]string{
		{"ipStr", "macStr"},
		{"var ", "let "},
		{`"sample"`, `"a","b"`},
		{`"sample"`, "run()"},
		{`"sample"`, `"a\x20"`},
		{"02:00", "03:00"},
		{"sample", "ä"},
	} {
		reject(strings.Replace(s, pair[0], pair[1], 1), p, errFormat)
	}
	reject(s+s, p, errFormat)
	reject(s+strings.Repeat(" ", 4096), p, errFormat)
	reject(strings.Replace(s, "71093", "private", 1), p, errUnsupported)
	reject(strings.Replace(s, "V6", "V7", 1), p, errUnsupported)
	for _, k := range []string{"state", "trunk_info", "spd_cfg", "spd_act", "fc_cfg", "fc_act"} {
		start := strings.Index(p, k+": [") + len(k+": [")
		end := start + strings.Index(p[start:], "]")
		for _, tail := range []string{"0", "1, 0", "0, 1", "0, 0, 0"} {
			reject(s, p[:end-4]+tail+p[end:], errFormat)
		}
		reject(s, strings.Replace(p, k, "other", 1), errFormat)
	}
	for _, pair := range [][2]string{
		{"= 8", "= 9"},
		{"var ", "let "},
		{"state", `"state"`},
		{"state", "state_info"},
		{"spd_cfg", "state"},
		{"[1", "new Array(1)"},
		{"[1", "[f()"},
		{"[1", "[01"},
		{"[1", "[true"},
		{"[1", "[2"},
		{"spd_cfg: [1", "spd_cfg: [0"},
		{"spd_cfg: [1", "spd_cfg: [7"},
		{"spd_act: [0", "spd_act: [1"},
		{"spd_act: [0", "spd_act: [7"},
		{"fc_act: [0", "fc_act: [2"},
		{"fc_cfg: [0", "fc_cfg: [-1"},
		{"trunk_info: [0", "trunk_info: [9999999999999999999999"},
	} {
		reject(s, strings.Replace(p, pair[0], pair[1], 1), errFormat)
	}
	for _, extra := range []string{p, "var trunk_info = ['LAG'];", "var selState = new Array(24);", "load();", strings.Repeat(" ", 4096)} {
		reject(s, p+extra, errFormat)
	}
	reject(fixture(t, "system"), p, errFormat)
	reject(s, fixture(t, "ports"), errFormat)
}

func TestActualLabelEvidence(t *testing.T) {
	for _, code := range []string{"2", "3", "4"} {
		p, err := decodePort(1, "1", "1", code, "0", "0")
		if err != nil || !p.UsesStaticLabels || !p.AutoNeg || !p.Up {
			t.Error("unobserved actual mode", code)
		}
	}
	if _, err := decodePort(1, "0", "1", "5", "0", "0"); err != errFormat {
		t.Fatal("disabled with carrier")
	}
}
