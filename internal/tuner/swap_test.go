package tuner

import "testing"

// A commented "#/swapfile" line or a similarly-named device must not be
// mistaken for an existing entry — that would silently skip persistence.
func TestFstabHasDevice(t *testing.T) {
	cases := []struct {
		name    string
		content string
		want    bool
	}{
		{"present", "/swapfile none swap sw 0 0\n", true},
		{"present with whitespace", "   /swapfile\tnone\tswap sw 0 0\n", true},
		{"commented out", "#/swapfile none swap sw 0 0\n", false},
		{"commented with space", "# /swapfile none swap sw 0 0\n", false},
		{"different device with common prefix", "/swapfile2 none swap sw 0 0\n", false},
		{"device mentioned in another field", "/dev/sda1 /swapfile ext4 defaults 0 0\n", false},
		{"empty", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := fstabHasDevice(tc.content, "/swapfile"); got != tc.want {
				t.Errorf("fstabHasDevice(%q) = %v, want %v", tc.content, got, tc.want)
			}
		})
	}
}
