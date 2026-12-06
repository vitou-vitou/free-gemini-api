package api

import (
	"fmt"
	"os"
	"time"

	"goapi/notify"

	"github.com/gofiber/fiber/v3"
)

// HandleNotifyTest sends one alert on demand so an operator can confirm the
// Telegram wiring without waiting for a real worker or cookie failure.
//
// It only enqueues: the HTTP response says nothing about whether Telegram
// accepted the message, by design, because waiting here would put an outbound
// network call on the request path.
func HandleNotifyTest(c fiber.Ctx) error {
	if !notify.Enabled() {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
			"ok":    false,
			"error": "telegram not configured",
			"hint":  "set TELEGRAM_BOT_TOKEN and TELEGRAM_CHAT_ID",
		})
	}

	host, err := os.Hostname()
	if err != nil || host == "" {
		host = "unknown"
	}

	notify.Send(notify.Warn, "Manual notification test",
		fmt.Sprintf("host=%s at=%s", host, time.Now().UTC().Format(time.RFC3339)))

	return c.Status(fiber.StatusAccepted).JSON(fiber.Map{
		"ok":       true,
		"queued":   true,
		"delivery": "asynchronous",
	})
}
