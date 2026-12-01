package mediamtx

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ConfigPath is the subset of a MediaMTX path configuration BombeCam manages.
type ConfigPath struct {
	Name           string `json:"name"`
	Source         string `json:"source"`
	SourceOnDemand bool   `json:"sourceOnDemand"`
	// SourceOnDemandStartTimeout is how long a reader waits while the relay
	// dials its source, and SourceOnDemandCloseAfter is how long the relay
	// stays up after its last reader leaves.
	SourceOnDemandStartTimeout string `json:"sourceOnDemandStartTimeout"`
	SourceOnDemandCloseAfter   string `json:"sourceOnDemandCloseAfter"`
}

var apiClient = &http.Client{Timeout: 3 * time.Second}

func apiDo(method, u string, body any) error {
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, u, rd)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := apiClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("mediamtx %s %s: %d %s", method, u, resp.StatusCode, strings.TrimSpace(string(msg)))
	}
	return nil
}

// ListConfigPaths returns the configured paths (not the live ones).
func ListConfigPaths(apiBase string) ([]ConfigPath, error) {
	resp, err := apiClient.Get(strings.TrimRight(apiBase, "/") + "/v3/config/paths/list?itemsPerPage=1000")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("mediamtx api returned %d", resp.StatusCode)
	}
	var list struct {
		Items []ConfigPath `json:"items"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
		return nil, err
	}
	return list.Items, nil
}

// ProxyPathConfig is the configuration of a path that relays another path of
// the same MediaMTX on demand (BombeCam's friendly stream names).
//
// The two timeouts are not MediaMTX's defaults, which are both 10 s. A reader
// that reconnects after the relay closed waits for the whole start sequence
// again, and a camera that takes longer than 10 s to produce its first
// keyframe fails the reader outright. A longer start wait and a longer idle
// window remove both failures without changing what happens on screen.
func ProxyPathConfig(source string) map[string]any {
	return map[string]any{
		"source":                     source,
		"sourceOnDemand":             true,
		"rtspTransport":              "tcp",
		"sourceOnDemandStartTimeout": RelayStartTimeout,
		"sourceOnDemandCloseAfter":   RelayCloseAfter,
	}
}

// RelayStartTimeout and RelayCloseAfter are the on-demand timeouts of a
// friendly stream path, in the form MediaMTX reports them back: it parses a
// duration and prints it normalized ("1m" is read as "1m0s"), so the values
// here must be normalized too or every poll would see the path as stale.
const (
	// RelayStartTimeout bounds the wait for a camera to start publishing. It
	// must outlast the gateway's own cold start (network attach, first
	// keyframe), which routinely passes 10 s.
	RelayStartTimeout = "1m0s"
	// RelayCloseAfter keeps the relay up between readers, so a viewer that
	// reloads, or an NVR that reconnects, does not pay for a cold start twice.
	RelayCloseAfter = "1m0s"
)

// AddConfigPath adds a path configuration (MediaMTX applies it at once).
func AddConfigPath(apiBase, name string, cfg map[string]any) error {
	return apiDo(http.MethodPost, strings.TrimRight(apiBase, "/")+"/v3/config/paths/add/"+url.PathEscape(name), cfg)
}

// PatchConfigPath changes a path configuration.
func PatchConfigPath(apiBase, name string, cfg map[string]any) error {
	return apiDo(http.MethodPatch, strings.TrimRight(apiBase, "/")+"/v3/config/paths/patch/"+url.PathEscape(name), cfg)
}

// DeleteConfigPath removes a path configuration.
func DeleteConfigPath(apiBase, name string) error {
	return apiDo(http.MethodDelete, strings.TrimRight(apiBase, "/")+"/v3/config/paths/delete/"+url.PathEscape(name), nil)
}
