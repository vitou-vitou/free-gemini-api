package gemini

import (
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	http "github.com/bogdanfinn/fhttp"
)

// Seam: GeminiClient.cookieHeader() — the Cookie header the HTTP client sends.
// A live Chrome jar can rotate __Secure-1PSIDTS after loadCookies froze RawCookies.

func TestCookieHeaderUsesJarAfterPSIDTSRotation(t *testing.T) {
	c, err := NewClient("guest")
	if err != nil {
		t.Fatal(err)
	}
	c.RawCookies = "__Secure-1PSIDTS=oldts; SID=sidvalue"

	u, _ := url.Parse("https://gemini.google.com")
	c.client.GetCookieJar().SetCookies(u, []*http.Cookie{
		{Name: "__Secure-1PSIDTS", Value: "newts", Path: "/"},
		{Name: "SID", Value: "sidvalue", Path: "/"},
	})

	got := c.cookieHeader()
	if !strings.Contains(got, "__Secure-1PSIDTS=newts") {
		t.Fatalf("cookieHeader after rotate = %q, want newts from jar", got)
	}
	if strings.Contains(got, "oldts") {
		t.Fatalf("cookieHeader still sent frozen RawCookies: %q", got)
	}
}

func TestAccountIDStableWhenPSIDRotates(t *testing.T) {
	sid := "Aa1Bb2Cc3Dd4Ee5"
	before := getAccountIDFromCookies([]CookieObject{
		{Name: "__Secure-1PSID", Value: "PSID_FIRST_ROTATION_VALUE"},
		{Name: "SID", Value: sid},
	})
	after := getAccountIDFromCookies([]CookieObject{
		{Name: "__Secure-1PSID", Value: "PSID_SECOND_ROTATION_VALUE"},
		{Name: "SID", Value: sid},
	})
	if before != after {
		t.Fatalf("account id changed on PSID rotate: %q -> %q", before, after)
	}
	if before != "Aa1Bb2Cc3D" {
		t.Fatalf("account id = %q, want SID prefix Aa1Bb2Cc3D", before)
	}
}

func TestWaitUntilFileNewerSeesWrite(t *testing.T) {
	dir := t.TempDir()
	p := dir + "/account.json"
	if err := os.WriteFile(p, []byte("[]"), 0644); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		time.Sleep(30 * time.Millisecond)
		_ = os.WriteFile(p, []byte("[1]"), 0644)
		later := st.ModTime().Add(2 * time.Second)
		_ = os.Chtimes(p, later, later)
	}()
	if !waitUntilFileNewer(p, st.ModTime(), time.Second) {
		t.Fatal("expected push to make cookie file newer")
	}
}

func TestReloadJarAfterChromePushNoWorkers(t *testing.T) {
	c, err := NewClient("guest")
	if err != nil {
		t.Fatal(err)
	}
	c.cookiesFile = t.TempDir() + "/account.json"
	err = c.reloadJarAfterChromePush(50 * time.Millisecond)
	if err == nil || !strings.Contains(err.Error(), "chrome_session_offline") {
		t.Fatalf("got %v, want chrome_session_offline", err)
	}
}
