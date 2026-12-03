// Command osaiokeys watches and refreshes the Osaio pair built into
// BombeCam releases.
//
// Upstream publishes the current pair inside their released binaries (the
// values travel obscured in the binary; nothing else carries them). This
// tool reads those blobs from an upstream gateway binary, either to compare
// them against the digest stored in the repository variable used by the
// watch workflow, or to decode them and set the OSAIO_* secrets directly.
//
//	go run ./tools/osaiokeys -digest ./bombecam-gateway
//	  Print the SHA-256 digest of the pair, for the watch workflow to
//	  compare against the OSAIO_KEYS_DIGEST variable. Nothing secret is
//	  printed: the blobs are already visible in the published binary.
//
//	go run ./tools/osaiokeys -set ./bombecam-gateway
//	  Decode both blobs and load them into the repository secrets
//	  OSAIO_SERVER_KEY and OSAIO_APP_ID with
//	  gh secret set. The workflow that bakes them into releases
//	  (.github/workflows/release.yml and addon.yml) picks them up on the
//	  next tag; existing tags are not affected. Nothing is printed; the
//	  values go straight from the binary to gh.
//
// Get the binary to feed it with:
//
//	docker pull ghcr.io/fever-r/bombecam-gateway:latest
//	cid=$(docker create ghcr.io/fever-r/bombecam-gateway:latest)
//	docker cp "$cid:/usr/local/bin/bombecam-gateway" ./bombecam-gateway
//	docker rm "$cid"
//
// Run -set from the repository checkout; gh resolves the repository from
// the git remote.
package main

import (
	"crypto/sha256"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strings"

	"github.com/Fever-r/BombeCam/internal/obscure"
)

var blobRe = regexp.MustCompile(`obs1\.[A-Za-z0-9_-]+`)

func main() {
	digest := flag.String("digest", "", "print the digest of the pair in this upstream binary")
	set := flag.String("set", "", "decode the pair in this upstream binary and set the repo secrets")
	flag.Parse()
	if (*digest == "") == (*set == "") {
		fmt.Fprintln(os.Stderr, "usage: osaiokeys -digest <binary> | -set <binary>")
		os.Exit(2)
	}
	path := *digest
	if *set != "" {
		path = *set
	}
	digestBytes, appID, serverKey, err := readPair(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "osaiokeys:", err)
		os.Exit(1)
	}
	if *digest != "" {
		fmt.Printf("%x\n", digestBytes)
		return
	}
	if err := setSecret("OSAIO_SERVER_KEY", serverKey); err != nil {
		fmt.Fprintln(os.Stderr, "osaiokeys:", err)
		os.Exit(1)
	}
	if err := setSecret("OSAIO_APP_ID", appID); err != nil {
		fmt.Fprintln(os.Stderr, "osaiokeys:", err)
		os.Exit(1)
	}
	fmt.Println("secrets OSAIO_SERVER_KEY and OSAIO_APP_ID updated from", path)
	fmt.Println("the values reach builds only via the next release tag; cut one when ready")
}

// readPair returns the pair digest, the decoded app ID and the decoded
// server key. It fails when the binary does not hold exactly one plausible
// pair, rather than guessing.
func readPair(path string) (digest [32]byte, appID, serverKey string, err error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return digest, "", "", err
	}
	unique := map[string]bool{}
	for _, m := range blobRe.FindAll(data, -1) {
		unique[string(m)] = true
	}
	// The upstream binary also carries the obscured values once each; the
	// fork's own binaries would carry the same shape, so the ambiguity rule
	// is the same: exactly two blobs, each decoding cleanly.
	blobs := make([]string, 0, len(unique))
	for b := range unique {
		blobs = append(blobs, b)
	}
	sort.Strings(blobs)
	if len(blobs) != 2 {
		return digest, "", "", fmt.Errorf("%s: found %d distinct obs1 blobs, expected 2", path, len(blobs))
	}
	for _, b := range blobs {
		id, key := obscure.Reveal("app_id", b), obscure.Reveal("server_key", b)
		switch {
		case plain(id) && len(id) == 16 && appID == "":
			appID = id
		case plain(key) && len(key) == 32 && serverKey == "":
			serverKey = key
		default:
			return digest, "", "", fmt.Errorf("%s: blob does not decode as an app ID or a server key", b)
		}
	}
	digest = sha256.Sum256([]byte(strings.Join(blobs, "\n")))
	return digest, appID, serverKey, nil
}

// plain reports whether s is printable hex, the shape both values have.
func plain(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'f') {
			return false
		}
	}
	return true
}

func setSecret(name, value string) error {
	cmd := exec.Command("gh", "secret", "set", name, "--body", value)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("gh secret set %s: %w", name, err)
	}
	return nil
}
