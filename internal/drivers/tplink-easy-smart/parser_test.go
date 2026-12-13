package tplinkeasysmart

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/TechBlueprints/disunified/internal/devicemodel"
)

// Every page and mutation in this package is synthetic, never a capture.
func fixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("testdata/synthetic/" + name + ".htm")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestSyntheticSystem(t *testing.T) {
	page := fixture(t, "system")
	s, err := parseSystem(page)
	if err != nil || s.Vendor != "TP-Link" || s.Model != "TL-SG108E(UN) V6.0" || s.Version != "synthetic-v1" || s.MAC != "02:00:00:00:00:08" {
		t.Fatal("system identity")
	}
	for _, tc := range []struct {
		from, to string
		want     error
	}{
		{"V6.0", "V5.0", errUnsupported},
		{"synthetic-v1", "other", errUnsupported},
		{"macStr", "mac", errFormat},
		{"02:00", "03:00", errFormat},
		{"02:00:00:00:00:08", "00:00:00:00:00:00", errFormat},
		{"info_ds", "other", errFormat},
		{"</script>", "alert(1)</script>", errFormat},
		{"<script>", "<script src='x'>", errFormat},
		{"[\"synthetic-v1\"]", "[getVersion()]", errFormat},
	} {
		if _, err := parseSystem(strings.Replace(page, tc.from, tc.to, 1)); !errors.Is(err, tc.want) {
			t.Errorf("mutation %s: %v", tc.from, err)
		}
	}
	if _, err := parseSystem(page + page); err == nil {
		t.Error("duplicate")
	}
}

func TestSyntheticPorts(t *testing.T) {
	page := fixture(t, "ports")
	ports, err := parsePorts(page)
	if err != nil || len(ports) != 8 {
		t.Fatal("expected eight ports", err)
	}
	for i, p := range ports {
		if p.Media != devicemodel.MediaCopper1G || !p.Present || p.Index != i+1 || p.SpeedCaps != nil || p.Lanes != 1 || p.IfName == "" {
			t.Errorf("port %d layout", i+1)
		}
		if p.Up != (i != 1 && i != 2) || p.Enabled != (i != 2) || p.SpeedMbps != []int{1000, 0, 0, 100, 10, 10, 100, 100}[i] || p.FullDuplex != (i == 0 || i == 3 || i == 5 || i == 7) {
			t.Errorf("port %d state", i+1)
		}
	}
	if !ports[0].AutoNeg || ports[3].AutoNeg || ports[3].AdminSpeed != 100 {
		t.Error("admin speed")
	}
	for _, tc := range [][2]string{
		{" = 8", " = 7"}, {"[6,", "[0,"}, {"[6,", "[1,"}, {"[6,", "[99,"}, {"[6,", "["}, {"[6,", "[6,6,"},
		{"[true", "[false"}, {"[true", "[null"}, {"[1,", "[9,"}, {"spd_act", "state"}, {"5,2,3", "6,2,3"},
		{"</script>", "</script><script></script>"},
	} {
		if _, err := parsePorts(strings.Replace(page, tc[0], tc[1], 1)); err == nil {
			t.Errorf("accepted mutation %s to %s", tc[0], tc[1])
		}
	}
}

func TestSyntheticStatistics(t *testing.T) {
	page := fixture(t, "statistics")
	slots, err := parseStatistics(page)
	if err != nil || len(slots) != 16 || slots[0] == nil || *slots[0] != 0 || slots[1] != nil || slots[2] == nil || *slots[2] != 13 {
		t.Fatal("missing and observed slots", err)
	}
	for _, v := range []string{"", "-1,", "18446744073709551616,", "false,", "1,2,", "1.1,"} {
		if _, err := parseStatistics(strings.Replace(page, "0,", v, 1)); err == nil {
			t.Error("invalid statistics", v)
		}
	}
	if _, err := parseStatistics(strings.Replace(page, "pkts", "unknown", 1)); err == nil {
		t.Fatal("missing statistics")
	}
}
