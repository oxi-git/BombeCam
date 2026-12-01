package mediamtx

import "testing"

// A friendly stream path relays the camera on demand. MediaMTX's own default
// for both windows is 10 s, which is short enough that a reader that
// reconnects after a gap restarts the relay from scratch. These tests pin the
// values BombeCam sends so they cannot drift back to the defaults, and pin the
// normalized spelling MediaMTX reports, which syncMediaAliases compares
// against (a mismatch would repatch the path on every poll).
func TestProxyPathConfig_OnDemandWindows(t *testing.T) {
	cfg := ProxyPathConfig("rtsp://127.0.0.1:8554/abc")
	if cfg["sourceOnDemandStartTimeout"] != RelayStartTimeout {
		t.Errorf("start timeout = %v, want %s", cfg["sourceOnDemandStartTimeout"], RelayStartTimeout)
	}
	if cfg["sourceOnDemandCloseAfter"] != RelayCloseAfter {
		t.Errorf("close after = %v, want %s", cfg["sourceOnDemandCloseAfter"], RelayCloseAfter)
	}
	if cfg["sourceOnDemand"] != true || cfg["rtspTransport"] != "tcp" {
		t.Errorf("relay flags changed: %+v", cfg)
	}
}

func TestRelayDurationsAreNormalized(t *testing.T) {
	// MediaMTX parses a duration and prints it back normalized, so the
	// constants must already be in that form; otherwise the path would never
	// compare equal and would be rewritten on every sync.
	for _, s := range []string{RelayStartTimeout, RelayCloseAfter} {
		if s == "" || s[len(s)-2:] != "0s" {
			t.Errorf("%q is not a normalized duration (want a form such as 1m0s)", s)
		}
	}
}
