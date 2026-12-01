package main

import (
	"strings"
	"testing"
)

// An operator who fills OSAIO_COUNTRY with a region ("eu", "us") used to get
// "Account country calling code is required" and no sign-in attempt at all,
// because the value never reached Osaio. The locale can name the country, so
// the login should fall back to it instead of giving up.
func TestLoginFallsBackToLocaleWhenCountryIsNotACallingCode(t *testing.T) {
	t.Setenv("OSAIO_COUNTRY", "eu")
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_MESSAGES", "")
	t.Setenv("LANG", "it_IT.UTF-8")

	sm := NewSessionManager("eu", "", nil)
	// There is no cloud client, so the call stops right after the country is
	// resolved; what matters here is that it gets past the country check.
	defer func() { _ = recover() }()
	_ = sm.Login("someone@example.com", "secret")

	if got := sm.Country(); got != "39" {
		t.Errorf("country = %q; want 39 from the Italian locale", got)
	}
}

// An explicit calling code is still used as-is, including a plus sign.
func TestLoginAcceptsExplicitCallingCode(t *testing.T) {
	t.Setenv("LANG", "it_IT.UTF-8")

	sm := NewSessionManager("+44", "", nil)
	if err := sm.Login("someone@example.com", "secret"); err == nil {
		t.Fatal("Login returned no error with no cloud client")
	}
	if got := sm.Country(); got != "44" {
		t.Errorf("country = %q; want 44", got)
	}
}

// With no code and no usable locale there is nothing to guess: the message
// must say what to do rather than silently sending an empty country.
func TestLoginReportsMissingCountryWhenNothingIsKnown(t *testing.T) {
	t.Setenv("OSAIO_COUNTRY", "")
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_MESSAGES", "")
	t.Setenv("LANG", "")

	sm := NewSessionManager("", "", nil)
	err := sm.Login("someone@example.com", "secret")
	if err == nil {
		t.Fatal("Login returned no error with no cloud client")
	}
	if !strings.Contains(err.Error(), "country") {
		t.Errorf("error does not mention the country: %v", err)
	}
}
