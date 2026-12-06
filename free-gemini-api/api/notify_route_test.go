package api

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"goapi/notify"

	"github.com/gofiber/fiber/v3"
)

// clearNotifyEnv removes ambient Telegram config so notify.Start() cannot pick
// it up from the developer's shell or CI environment.
func clearNotifyEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{
		"TELEGRAM_BOT_TOKEN", "TELEGRAM_CHAT_ID",
		"TELEGRAM_API_BASE", "TELEGRAM_MIN_LEVEL", "TELEGRAM_COOLDOWN",
	} {
		t.Setenv(k, "")
	}
}

func newNotifyTestApp() *fiber.App {
	app := fiber.New()
	app.Post("/admin/notify/test", HandleNotifyTest)
	return app
}

func TestNotifyTestRouteNotConfigured(t *testing.T) {
	clearNotifyEnv(t)

	resp, err := newNotifyTestApp().Test(httptest.NewRequest("POST", "/admin/notify/test", nil))
	if err != nil {
		t.Fatalf("POST /admin/notify/test failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 when Telegram is unconfigured, got %d", resp.StatusCode)
	}

	body, _ := io.ReadAll(resp.Body)
	var payload struct {
		OK    bool   `json:"ok"`
		Error string `json:"error"`
		Hint  string `json:"hint"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}
	if payload.OK {
		t.Fatal("ok must be false when alerts are disabled")
	}
	if payload.Error == "" || payload.Hint == "" {
		t.Fatalf("expected error and hint fields, got %s", body)
	}
}

func TestNotifyTestRouteQueuesWhenConfigured(t *testing.T) {
	clearNotifyEnv(t)

	// notify keeps process-wide state and exposes no reset, so this test points
	// the sender at a throwaway local endpoint instead of the real Telegram API.
	delivered := make(chan struct{}, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case delivered <- struct{}{}:
		default:
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	t.Setenv("TELEGRAM_BOT_TOKEN", "test-token")
	t.Setenv("TELEGRAM_CHAT_ID", "12345")
	t.Setenv("TELEGRAM_API_BASE", srv.URL)
	notify.Start()

	if !notify.Enabled() {
		t.Fatal("notify should report enabled once configured")
	}

	resp, err := newNotifyTestApp().Test(httptest.NewRequest("POST", "/admin/notify/test", nil))
	if err != nil {
		t.Fatalf("POST /admin/notify/test failed: %v", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	// 202, not 200: the handler only enqueues, delivery happens off this path.
	if resp.StatusCode != http.StatusAccepted {
		t.Fatalf("expected 202 when configured, got %d: %s", resp.StatusCode, body)
	}

	var payload struct {
		OK       bool   `json:"ok"`
		Queued   bool   `json:"queued"`
		Delivery string `json:"delivery"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}
	if !payload.OK || !payload.Queued {
		t.Fatalf("expected ok and queued true, got %s", body)
	}
	if payload.Delivery != "asynchronous" {
		t.Fatalf("delivery should be reported asynchronous, got %q", payload.Delivery)
	}

	// The alert must actually reach the endpoint, otherwise this proves nothing.
	select {
	case <-delivered:
	case <-time.After(3 * time.Second):
		t.Fatal("no alert reached the Telegram endpoint")
	}
}
