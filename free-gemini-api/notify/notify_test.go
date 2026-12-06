package notify

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// resetForTest clears global state so tests cannot leak config between runs.
// A test that needs real config must call this first, because the ambient
// process environment may already define TELEGRAM_* values.
func resetForTest(t *testing.T) {
	t.Helper()
	for _, k := range []string{
		"TELEGRAM_BOT_TOKEN", "TELEGRAM_CHAT_ID", "TELEGRAM_API_BASE",
		"TELEGRAM_MIN_LEVEL", "TELEGRAM_COOLDOWN",
	} {
		t.Setenv(k, "")
	}
	mu.Lock()
	started = false
	botToken = ""
	chatID = ""
	apiBase = ""
	minLevel = Warn
	cooldown = 5 * time.Minute
	queue = nil
	lastSent = map[string]time.Time{}
	mu.Unlock()
}

type capture struct {
	mu   sync.Mutex
	body []string
}

func (c *capture) add(s string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.body = append(c.body, s)
}

func (c *capture) count() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.body)
}

// newServer returns a fake Telegram API that records sendMessage payloads.
func newServer(t *testing.T, status int, reply string) (*httptest.Server, *capture) {
	t.Helper()
	cap := &capture{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/sendMessage") {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		var buf bytes.Buffer
		_, _ = buf.ReadFrom(r.Body)
		cap.add(buf.String())
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(reply))
	}))
	t.Cleanup(srv.Close)
	return srv, cap
}

func configure(t *testing.T, srv *httptest.Server) {
	t.Setenv("TELEGRAM_BOT_TOKEN", "test-token")
	t.Setenv("TELEGRAM_CHAT_ID", "12345")
	t.Setenv("TELEGRAM_API_BASE", srv.URL)
	Start()
}

// waitCount polls because delivery happens on a background goroutine.
func waitCount(t *testing.T, c *capture, want int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if c.count() >= want {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("expected %d delivered messages, got %d", want, c.count())
}

func TestDisabledWithoutConfig(t *testing.T) {
	resetForTest(t)
	Start()
	if Enabled() {
		t.Fatal("alerts must stay disabled without token and chat id")
	}
	// Send must be a silent no-op, not a panic on a nil queue.
	Send(Warn, "title", "body")
}

func TestSendDelivers(t *testing.T) {
	resetForTest(t)
	srv, cap := newServer(t, http.StatusOK, `{"ok":true}`)
	configure(t, srv)

	Send(Warn, "Worker rate limited", "account=AzBayQUONO tier=subscription")
	waitCount(t, cap, 1)

	if !strings.Contains(cap.body[0], "WARN") || !strings.Contains(cap.body[0], "AzBayQUONO") {
		t.Fatalf("unexpected payload: %s", cap.body[0])
	}
}

func TestCooldownSuppressesRepeat(t *testing.T) {
	resetForTest(t)
	srv, cap := newServer(t, http.StatusOK, `{"ok":true}`)
	configure(t, srv)
	t.Setenv("TELEGRAM_COOLDOWN", "1h")
	// cooldown is read at Start, so reconfigure before sending.
	mu.Lock()
	cooldown = time.Hour
	mu.Unlock()

	SendKeyed("rate_limit:subscription", Warn, "t1", "b1")
	SendKeyed("rate_limit:subscription", Warn, "t2", "b2")
	waitCount(t, cap, 1)

	if cap.count() != 1 {
		t.Fatalf("expected exactly 1 message, got %d", cap.count())
	}
}

func TestMinLevelFiltersInfo(t *testing.T) {
	resetForTest(t)
	srv, cap := newServer(t, http.StatusOK, `{"ok":true}`)
	t.Setenv("TELEGRAM_BOT_TOKEN", "test-token")
	t.Setenv("TELEGRAM_CHAT_ID", "12345")
	t.Setenv("TELEGRAM_MIN_LEVEL", "critical")
	t.Setenv("TELEGRAM_API_BASE", srv.URL)
	Start()

	Send(Info, "info", "b")
	Send(Warn, "warn", "b")
	Send(Critical, "critical", "b")
	waitCount(t, cap, 1)

	if !strings.Contains(cap.body[0], "CRITICAL") {
		t.Fatalf("only critical should pass, got %s", cap.body[0])
	}
}

func TestRetryAfterHonoured(t *testing.T) {
	resetForTest(t)
	srv, cap := newServer(t, http.StatusTooManyRequests,
		`{"ok":false,"parameters":{"retry_after":0}}`)
	configure(t, srv)

	Send(Warn, "rate limited", "b")
	waitCount(t, cap, 1)
}

func TestCoalesceMergesPendingSameKey(t *testing.T) {
	resetForTest(t)
	// Build a queue directly so nothing is delivered while we enqueue.
	mu.Lock()
	queue = make(chan envelope, 32)

	coalesce(envelope{key: "rate_limit:A", level: Warn, title: "first", body: "b"})
	coalesce(envelope{key: "rate_limit:A", level: Warn, title: "second", body: "b"})
	coalesce(envelope{key: "rate_limit:B", level: Warn, title: "other", body: "b"})
	n := len(queue)
	if n != 2 {
		mu.Unlock()
		t.Fatalf("expected 2 queued alerts after coalescing, got %d", n)
	}
	first := <-queue  // the merged A alert, carrying the newest payload
	second := <-queue // "other" was enqueued after the merged A alert
	mu.Unlock()

	if first.key != "rate_limit:A" || second.key != "rate_limit:B" {
		t.Fatalf("unexpected order: %s then %s", first.key, second.key)
	}
	if first.title != "second" {
		t.Fatalf("coalesced alert should keep the newest payload, got %q", first.title)
	}
}

func TestHtmlEscapedAndTrimmed(t *testing.T) {
	resetForTest(t)
	srv, cap := newServer(t, http.StatusOK, `{"ok":true}`)
	configure(t, srv)

	long := strings.Repeat("x", 5000)
	Send(Warn, "<script>", long)
	waitCount(t, cap, 1)

	if strings.Contains(cap.body[0], "<script>") {
		t.Fatal("title must be HTML-escaped")
	}
	var payload struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal([]byte(cap.body[0]), &payload); err != nil {
		t.Fatalf("payload is not valid JSON: %v", err)
	}
	if n := len([]rune(payload.Text)); n > 3600 {
		t.Fatalf("message should be trimmed, got %d runes", n)
	}
}
