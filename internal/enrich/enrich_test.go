package enrich

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLookupPrefersMACOverIP(t *testing.T) {
	arp := filepath.Join(t.TempDir(), "arp")
	devices := filepath.Join(t.TempDir(), "devices.txt")
	os.WriteFile(arp, []byte("192.168.1.14 0x1 0x0 00:00:00:00:00:00 * wlan0\n192.168.1.14 0x1 0x2 a6:1d:b9:89:7a:8d * eth0\n"), 0o600)
	os.WriteFile(devices, []byte("A6-1D-B9-89-7A-8D kid-phone\n192.168.1.14 stale-name\n192.168.1.3 printer\n"), 0o600)
	hosts, _ := LoadHosts(devices)
	e := New(time.Minute, false, hosts)
	e.arpPath = arp
	for ip, want := range map[string]string{"192.168.1.14": "kid-phone", "192.168.1.3": "printer"} {
		if got := e.Lookup(ip); got != want {
			t.Errorf("Lookup(%s) = %q, want %q", ip, got, want)
		}
	}
}
