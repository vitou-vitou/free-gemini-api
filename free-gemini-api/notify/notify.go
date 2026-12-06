// Package notify sends operational alerts (Telegram today) off the request path.
//
// Design rules, because alert spam is what gets a notifier switched off:
//   - never block or fail a request: Send only enqueues
//   - dedupe per key with a cooldown, since pool states are levels not events
//   - one worker goroutine, bounded queue, drops oldest when full
//   - secrets never appear in a message; callers pass ids and tiers only
package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

// Level is alert severity. MinLevel filters the noisy end.
type Level int

const (
	Info Level = iota
	Warn
	Critical
)

func (l Level) String() string {
	switch l {
	case Critical:
		return "CRITICAL"
	case Warn:
		return "WARN"
	default:
		return "INFO"
	}
}

var (
	mu       sync.Mutex
	botToken string
	chatID   string
	apiBase  string
	minLevel = Warn
	cooldown = 5 * time.Minute
	client   = &http.Client{Timeout: 10 * time.Second}
	queue    chan envelope
	lastSent = map[string]time.Time{}
	started  bool
)

type envelope struct {
	key   string
	level Level
	title string
	body  string
}

// Start reads config and launches the single sender goroutine. Safe to call
// once at boot; a no-op when Telegram is not configured.
func Start() {
	mu.Lock()
	defer mu.Unlock()
	if started {
		return
	}
	botToken = strings.TrimSpace(os.Getenv("TELEGRAM_BOT_TOKEN"))
	chatID = strings.TrimSpace(os.Getenv("TELEGRAM_CHAT_ID"))
	if botToken == "" || chatID == "" {
		log.Println("🔕 [notify] Telegram not configured (TELEGRAM_BOT_TOKEN/TELEGRAM_CHAT_ID) - alerts disabled")
		return
	}
	apiBase = strings.TrimRight(envOr("TELEGRAM_API_BASE", "https://api.telegram.org"), "/")
	if v := strings.TrimSpace(os.Getenv("TELEGRAM_MIN_LEVEL")); v != "" {
		switch strings.ToLower(v) {
		case "info":
			minLevel = Info
		case "warn":
			minLevel = Warn
		case "critical":
			minLevel = Critical
		default:
			log.Printf("🔕 [notify] unknown TELEGRAM_MIN_LEVEL %q, using warn", v)
		}
	}
	if v := strings.TrimSpace(os.Getenv("TELEGRAM_COOLDOWN")); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			cooldown = d
		}
	}
	queue = make(chan envelope, 32)
	started = true
	go sender()
	log.Printf("📣 [notify] Telegram alerts enabled (min_level=%s, cooldown=%s)", minLevel, cooldown)
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// Enabled reports whether alerts will actually be delivered.
func Enabled() bool {
	mu.Lock()
	defer mu.Unlock()
	return started
}

// Send enqueues an alert. Never blocks on the network, never returns an error:
// a failed alert must not become a failed chat completion.
func Send(level Level, title, body string) {
	SendKeyed("", level, title, body)
}

// SendKeyed enqueues an alert suppressed for `cooldown` if the same key fired
// recently. Use the stable identity of the condition ("rate_limit:tier",
// "cookie_expired:profile_3"), not a per-request value.
func SendKeyed(key string, level Level, title, body string) {
	mu.Lock()
	if !started || level < minLevel {
		mu.Unlock()
		return
	}
	if key != "" {
		if t, ok := lastSent[key]; ok && time.Since(t) < cooldown {
			mu.Unlock()
			return
		}
		lastSent[key] = time.Now()
		pruneLocked()
	}
	// coalesce folds a repeat of the same condition into the pending alert
	// instead of queueing a second message.
	coalesce(envelope{key: key, level: level, title: title, body: body})
	mu.Unlock()
}

func pruneLocked() {
	if len(lastSent) < 512 {
		return
	}
	cut := time.Now().Add(-4 * cooldown)
	for k, t := range lastSent {
		if t.Before(cut) {
			delete(lastSent, k)
		}
	}
}

// coalesce folds an alert into the previous queued one when they share a key
// and that alert has not been sent yet. A 429 storm across five workers then
// produces one message carrying the newest counts, not five messages.
//
// Caller must hold mu.
func coalesce(e envelope) {
	pending := make([]envelope, 0, len(queue)+1)
	folded := false
drain:
	for {
		select {
		case prev := <-queue:
			if !folded && prev.key == e.key {
				folded = true
				continue
			}
			pending = append(pending, prev)
		default:
			pending = append(pending, e)
			break drain
		}
	}
	// Bounded queue: if the drain above did not free enough room, drop the
	// oldest pending alert rather than block a request.
	hardCap := 32
	for len(pending) > hardCap {
		pending = pending[1:]
	}
	for _, p := range pending {
		queue <- p
	}
}

func sender() {
	for e := range queue {
		deliver(e)
	}
}

func deliver(e envelope) {
	text := fmt.Sprintf("<b>[%s] %s</b>\n%s", e.level, html.EscapeString(e.title), html.EscapeString(e.body))
	if r := len([]rune(text)); r > 3500 {
		text = string([]rune(text)[:3500]) + "…\n"
	}
	payload, err := json.Marshal(map[string]any{
		"chat_id":    chatID,
		"parse_mode": "HTML",
		"text":       text,
	})
	if err != nil {
		log.Printf("🔕 [notify] marshal failed: %v", err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()

	// Telegram returns 429 with retry_after; honour it instead of hammering.
	for attempt := 0; attempt < 3; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost,
			apiBase+"/bot"+botToken+"/sendMessage", bytes.NewReader(payload))
		if err != nil {
			log.Printf("🔕 [notify] request build failed: %v", err)
			return
		}
		req.Header.Set("Content-Type", "application/json")

		resp, err := client.Do(req)
		if err != nil {
			log.Printf("🔕 [notify] send failed (attempt %d/3): %v", attempt+1, err)
			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Duration(attempt+1) * 500 * time.Millisecond):
			}
			continue
		}
		body, _ := readAll(resp)
		if resp.StatusCode == http.StatusOK {
			return
		}
		if resp.StatusCode == http.StatusTooManyRequests {
			wait := parseRetryAfter(body)
			log.Printf("🔕 [notify] rate limited, waiting %s", wait)
			select {
			case <-ctx.Done():
				return
			case <-time.After(wait):
			}
			continue
		}
		log.Printf("🔕 [notify] rejected status=%d body=%s", resp.StatusCode, truncate(string(body), 200))
		return
	}
}

func parseRetryAfter(body []byte) time.Duration {
	var v struct {
		Parameters struct {
			RetryAfter int `json:"retry_after"`
		} `json:"parameters"`
	}
	if err := json.Unmarshal(body, &v); err == nil && v.Parameters.RetryAfter > 0 {
		return time.Duration(v.Parameters.RetryAfter)*time.Second + 250*time.Millisecond
	}
	return 2 * time.Second
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

// readAll drains and closes a response body.
func readAll(r *http.Response) ([]byte, error) {
	defer r.Body.Close()
	var buf bytes.Buffer
	_, err := buf.ReadFrom(r.Body)
	return buf.Bytes(), err
}
