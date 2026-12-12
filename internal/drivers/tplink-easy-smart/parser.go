package tplinkeasysmart

import (
	"encoding/json"
	"errors"
	"net"
	"regexp"
	"strconv"
	"strings"

	"github.com/TechBlueprints/disunified/internal/devicemodel"
)

// Provisional grammar based on docs/marvelous/COMPATIBILITY.md. The envelope,
// field order, boolean state, literal "down", and array sizes are deliberately
// synthetic. No real firmware is accepted. Match the entire bounded page so
// duplicate assignments, expressions and extra markup cannot be ignored.
const (
	prefix    = `^<!-- synthetic -->\s*<script>\s*`
	suffix    = `;\s*</script>\s*$`
	panel     = prefix + `var max_port_num = 8;\s*var all_info = `
	array     = `(\[[^\[\]<>]*\])`
	portCount = 8
)

var (
	errFormat      = errors.New("unexpected page format")
	errUnsupported = errors.New("unsupported hardware or firmware")
	systemPage     = regexp.MustCompile(prefix + `var info_ds = \{"hardwareStr":\["([^"<>]+)"\],"firmwareStr":\["([^"<>]+)"\],"macStr":\["([0-9a-fA-F:]+)"\]\}` + suffix)
	portsPage      = regexp.MustCompile(panel + `\{\s*"state":` + array + `,\s*"spd_cfg":` + array + `,\s*"spd_act":` + array + `\s*\}` + suffix)
	statsPage      = regexp.MustCompile(panel + `\{"pkts":` + array + `\}` + suffix)
)

func parseSystem(page string) (devicemodel.System, error) {
	m := systemPage.FindStringSubmatch(page)
	if m == nil {
		return devicemodel.System{}, errFormat
	}
	if m[1] != "TL-SG108E(UN) V6.0" || m[2] != "synthetic-v1" {
		return devicemodel.System{}, errUnsupported
	}
	mac, err := net.ParseMAC(m[3])
	if err != nil || len(mac) != 6 || mac[0]&1 != 0 || mac.String() == "00:00:00:00:00:00" {
		return devicemodel.System{}, errFormat
	}
	return devicemodel.System{Vendor: "TP-Link", Model: m[1], Version: m[2], MAC: mac.String()}, nil
}

// Reference speed codes only. Auto belongs to configuration, and neither
// zero nor any other unknown code establishes a physical link state.
func speed(code string) (mbps int, full bool) {
	switch code {
	case "2", "3":
		return 10, code == "3"
	case "4", "5":
		return 100, code == "5"
	case "6":
		return 1000, true
	}
	return 0, false
}

func parsePorts(page string) ([]devicemodel.Port, error) {
	m := portsPage.FindStringSubmatch(page)
	if m == nil {
		return nil, errFormat
	}
	var fields [3][]string
	for i, raw := range m[1:] {
		fields[i] = strings.SplitN(raw[1:len(raw)-1], ",", portCount+1)
		if len(fields[i]) != portCount {
			return nil, errFormat
		}
	}
	ports := make([]devicemodel.Port, portCount)
	for i := range ports {
		state, cfg, actual := fields[0][i], fields[1][i], fields[2][i]
		if state != "true" && state != "false" {
			return nil, errFormat
		}
		label := "Port " + strconv.Itoa(i+1)
		p := devicemodel.Port{
			Index: i + 1, IfName: label, Name: label,
			Lanes: 1, Present: true, Media: devicemodel.MediaCopper1G,
			Enabled: state == "true", AutoNeg: cfg == "1", Up: actual != `"down"`,
		}
		if !p.AutoNeg {
			p.AdminSpeed, _ = speed(cfg)
			if p.AdminSpeed == 0 {
				return nil, errFormat
			}
		}
		if p.Up {
			p.SpeedMbps, p.FullDuplex = speed(actual)
			if !p.Enabled || p.SpeedMbps == 0 || (!p.AutoNeg && cfg != actual) {
				return nil, errFormat
			}
		}
		ports[i] = p
	}
	return ports, nil
}

// parseStatistics preserves raw slots, including absent samples (nil).
// No direction, units, port mapping or counter width has been confirmed.
// Keep this offline and outside Snapshot until there is hardware evidence.
func parseStatistics(page string) ([]*uint64, error) {
	m := statsPage.FindStringSubmatch(page)
	var slots []*uint64
	if m == nil || strings.Count(m[1], ",") != 2*portCount-1 ||
		json.Unmarshal([]byte(m[1]), &slots) != nil || len(slots) != 2*portCount {
		return nil, errFormat
	}
	return slots, nil
}
