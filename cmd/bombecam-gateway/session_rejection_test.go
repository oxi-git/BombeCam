package main

import (
	"fmt"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/Fever-r/BombeCam/pkg/bridge"
)

// captureStdout runs fn and returns what it printed.
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	saved := os.Stdout
	os.Stdout = w
	done := make(chan string)
	go func() {
		b, _ := io.ReadAll(r)
		done <- string(b)
	}()
	fn()
	w.Close()
	os.Stdout = saved
	return <-done
}

// A rejection the page reports as one combined message must still leave the
// vendor's own reason in the log: "wrong password" and "your key is outdated"
// look identical on the page, and only the vendor code tells them apart.
func TestRejectedLoginLogsTheVendorReason(t *testing.T) {
	sm := NewSessionManager("39", "", nil)
	vendorErr := fmt.Errorf("%w: login code=1002 msg=account not found", bridge.ErrInvalidCredentials)
	got := captureStdout(t, func() { sm.recordLoginFailure(vendorErr) })

	if !strings.Contains(got, "refused the login") {
		t.Fatalf("the rejection was not logged: %q", got)
	}
	if !strings.Contains(got, "code=1002") {
		t.Errorf("the vendor's reason was not logged: %q", got)
	}
	if sm.lastError != rejectedSignInMessage {
		t.Errorf("the page message changed: %q", sm.lastError)
	}
	if sm.status != SessionStatusInvalidCredentials {
		t.Errorf("status = %v; want the invalid-credentials status", sm.status)
	}
}
