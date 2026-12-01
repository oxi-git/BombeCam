package main

import "testing"

// A profile with no account in it used to stop the start-up at "awaiting
// sign-in on the web page" and never try OSAIO_EMAIL/OSAIO_PASSWORD, so an
// add-on that had been started once before could never sign in from the
// options. These cover what that branch does with the country.
func TestNormalizedCountryAcceptsCallingCodes(t *testing.T) {
	for _, in := range []string{"39", "+39", "1", "44", " 1 ", "+351"} {
		got, ok := normalizedCountry(in)
		if !ok {
			t.Errorf("normalizedCountry(%q) rejected a calling code", in)
		}
		if got[0] == '+' {
			t.Errorf("normalizedCountry(%q) kept the plus sign: %q", in, got)
		}
	}
}

// The region option (us/eu) is not a calling code; accepting it would send
// "eu" to Osaio, which answers "Account country calling code is required".
func TestNormalizedCountryRejectsRegions(t *testing.T) {
	for _, in := range []string{"eu", "us", "", "abc", "1234", "0", "+"} {
		if got, ok := normalizedCountry(in); ok {
			t.Errorf("normalizedCountry(%q) accepted %q as a calling code", in, got)
		}
	}
}

// The add-on passes OSAIO_COUNTRY only when it looks like a calling code, and
// otherwise leaves it unset so detection can run.
func TestDetectHostCountryIgnoresNonCallingCodeEnv(t *testing.T) {
	t.Setenv("OSAIO_COUNTRY", "eu")
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_MESSAGES", "")
	t.Setenv("LANG", "it_IT.UTF-8")
	if got := detectHostCountry(); got != "39" {
		t.Errorf("detectHostCountry() = %q with a bogus OSAIO_COUNTRY; want the locale's 39", got)
	}
}

// A calling code in the environment still wins over the locale.
func TestDetectHostCountryPrefersCallingCodeEnv(t *testing.T) {
	t.Setenv("OSAIO_COUNTRY", "+44")
	t.Setenv("LANG", "it_IT.UTF-8")
	if got := detectHostCountry(); got != "44" {
		t.Errorf("detectHostCountry() = %q; want 44", got)
	}
}

// The add-on container has TZ from Home Assistant and no LANG at all; without
// this fallback the country stays unknown and the sign-in cannot run.
func TestDetectHostCountryUsesTimezoneWhenNoLocale(t *testing.T) {
	t.Setenv("OSAIO_COUNTRY", "eu")
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		t.Setenv(key, "")
	}
	t.Setenv("TZ", "Europe/Rome")
	if got := detectHostCountry(); got != "39" {
		t.Errorf("detectHostCountry() = %q; want 39 from TZ=Europe/Rome", got)
	}
}

// An unknowable zone must not guess a country.
func TestDetectHostCountryGivesUpOnUnknownZone(t *testing.T) {
	t.Setenv("OSAIO_COUNTRY", "")
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		t.Setenv(key, "")
	}
	t.Setenv("TZ", "UTC")
	if got := detectHostCountry(); got != "" {
		t.Errorf("detectHostCountry() = %q; want no guess for TZ=UTC", got)
	}
}

// The add-on drops a bad OSAIO_COUNTRY before starting the gateway, so the
// start-up receives nothing at all. That must not stop the sign-in: the value
// is inferred and the login runs.
func TestResolveStartupCountryFillsInAMissingValue(t *testing.T) {
	t.Setenv("OSAIO_COUNTRY", "")
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		t.Setenv(key, "")
	}
	t.Setenv("TZ", "Europe/Rome")
	if got := resolveStartupCountry(""); got != "39" {
		t.Errorf("resolveStartupCountry(\"\") = %q; want 39 from TZ", got)
	}
}

// A region in the option is replaced, not passed on.
func TestResolveStartupCountryReplacesARegion(t *testing.T) {
	t.Setenv("LANG", "it_IT.UTF-8")
	if got := resolveStartupCountry("eu"); got != "39" {
		t.Errorf("resolveStartupCountry(\"eu\") = %q; want 39", got)
	}
}

// A real calling code is kept exactly as given.
func TestResolveStartupCountryKeepsAValidCode(t *testing.T) {
	t.Setenv("LANG", "it_IT.UTF-8")
	if got := resolveStartupCountry("+44"); got != "44" {
		t.Errorf("resolveStartupCountry(\"+44\") = %q; want 44", got)
	}
}
