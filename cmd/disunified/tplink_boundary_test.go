package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TechBlueprints/disunified/internal/config"
	"github.com/TechBlueprints/disunified/internal/devicemodel"
)

// Exercise both option sources at the common entry point. Stop before
// runOne if registration ever changes, even in a test build.
func TestTPLinkUnavailableToServiceAndCollectOnce(t *testing.T) {
	const name = "tplink-easy-smart"
	if _, err := devicemodel.LookupDriver(name); err == nil {
		t.Fatal("unexpected registration")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "input.yaml")
	const input = `controller:
  host: localhost
devices:
  - name: offline
    driver: tplink-easy-smart
    url: http://[::1]:1
    auth: none
    control:
      allow_initial_changes: true
`
	if err := os.WriteFile(path, []byte(input), 0600); err != nil {
		t.Fatal(err)
	}
	f, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	f.StateDir = dir
	fromConfig := configOptions(f, f.Devices[0])
	fromFlags := options{driver: name, deviceURL: "http://[::1]:1", logger: fromConfig.logger}
	for _, o := range []options{fromFlags, fromConfig} {
		for _, once := range []bool{false, true} {
			o.collectOnce = once
			if err := runOne(t.Context(), o); err == nil || !strings.HasPrefix(err.Error(), `unknown driver "tplink-easy-smart"`) {
				t.Fatal("did not stop at lookup")
			}
		}
	}
	if files, err := os.ReadDir(dir); err != nil || len(files) != 1 {
		t.Fatal("unexpected state")
	}
}
