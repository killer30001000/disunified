package tplinkeasysmart

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/TechBlueprints/disunified/internal/devicemodel"
)

// Synthetic values with form metacharacters, generated for this test only.
func config(origin string) devicemodel.DriverConfig {
	return devicemodel.DriverConfig{URL: origin, Username: "synthetic+reader", Password: "synthetic&= %"}
}

func TestDriverBoundary(t *testing.T) {
	drv := Driver{}
	if drv.Name() != "tplink-easy-smart" || drv.Describe() == "" {
		t.Fatal("driver metadata")
	}
	if _, err := devicemodel.LookupDriver(drv.Name()); err == nil {
		t.Fatal("registered before service isolation")
	}
	dev := openMock(t, newMock(t, nil))
	if !reflect.DeepEqual(dev.Capabilities(), devicemodel.Capabilities{}) {
		t.Fatal("non-empty capabilities")
	}
	typ := reflect.TypeOf(dev)
	for i := range typ.NumMethod() {
		if !slices.Contains([]string{"Capabilities", "Close", "Collect", "Start"}, typ.Method(i).Name) {
			t.Errorf("unexpected method %s", typ.Method(i).Name)
		}
	}
	for _, forbidden := range []reflect.Type{
		reflect.TypeFor[devicemodel.Controller](),
		reflect.TypeFor[devicemodel.DeviceController](),
		reflect.TypeFor[devicemodel.VLANController](),
		reflect.TypeFor[devicemodel.AddressController](),
		reflect.TypeFor[devicemodel.ManagementIPv6Controller](),
		reflect.TypeFor[devicemodel.ClockController](),
		reflect.TypeFor[devicemodel.SyslogController](),
		reflect.TypeFor[devicemodel.FanModeController](),
		reflect.TypeFor[devicemodel.SSHKeyInstaller](),
		reflect.TypeFor[devicemodel.Locator](),
		reflect.TypeFor[devicemodel.Rebooter](),
		reflect.TypeFor[devicemodel.PortCycler](),
		reflect.TypeFor[devicemodel.PortRecoverer](),
		reflect.TypeFor[devicemodel.OutletController](),
		reflect.TypeFor[devicemodel.OutletCycler](),
		reflect.TypeFor[devicemodel.LaneProvider](),
		reflect.TypeFor[devicemodel.LaneVLANController](),
	} {
		if typ.Implements(forbidden) {
			t.Errorf("implements %v", forbidden)
		}
	}
}

func TestRejectConfig(t *testing.T) {
	origin := newMock(t, nil).URL
	for _, u := range []string{
		"", "%", "http://example.net:80", "https://192.0.2.1:443", "http://localhost:80",
		"http://[::1]", "http://[::1]:0", "http://synthetic@" + origin[7:], "ftp" + origin[4:],
		origin + "/", origin + "?", origin + "#", origin + "/logon.cgi", origin + "?write=1",
	} {
		if d, err := (Driver{}).Open(t.Context(), config(u)); err != errConfig || d != nil {
			t.Error("accepted invalid origin")
		}
	}
	for _, change := range []func(*devicemodel.DriverConfig){
		func(c *devicemodel.DriverConfig) { c.Username = "" },
		func(c *devicemodel.DriverConfig) { c.Password = "" },
		func(c *devicemodel.DriverConfig) { c.SSH = "example.net" },
		func(c *devicemodel.DriverConfig) { c.Options = map[string]string{"transport": "local"} },
		func(c *devicemodel.DriverConfig) {
			c.Options = map[string]string{"probe": "example.net", "state_dir": "."}
		},
	} {
		cfg := config(origin)
		change(&cfg)
		if _, err := (Driver{}).Open(t.Context(), cfg); err != errConfig {
			t.Error("accepted invalid config")
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := (Driver{}).Open(ctx, config(origin)); !errors.Is(err, context.Canceled) {
		t.Error("open ignored cancellation")
	}
}
