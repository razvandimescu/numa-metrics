package serve

import "testing"

func TestCheckListen(t *testing.T) {
	for c, ok := range map[struct{ addr, token string }]bool{
		{"127.0.0.1:9353", ""}: true, {"[::1]:9353", ""}: true, {"localhost:9353", ""}: true,
		{"192.168.1.50:9353", ""}: false, {"0.0.0.0:9353", ""}: false, {":9353", ""}: false,
		{":9353", "s3cret"}: true,
	} {
		if err := CheckListen(c.addr, c.token); (err == nil) != ok {
			t.Errorf("CheckListen(%q, %q) = %v, want ok=%v", c.addr, c.token, err, ok)
		}
	}
}
