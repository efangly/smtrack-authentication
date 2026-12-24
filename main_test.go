package main

import (
	"io"
	"net"
	"net/http"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The rate limiter keys on c.IP(), which must be the client behind the gateway.
func TestNewFiberConfig_ClientIPFromForwardedHeader(t *testing.T) {
	app := fiber.New(newFiberConfig())
	app.Get("/ip", func(c fiber.Ctx) error { return c.SendString(c.IP()) })

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	go func() { _ = app.Listener(ln, fiber.ListenConfig{DisableStartupMessage: true}) }()
	t.Cleanup(func() { _ = app.Shutdown() })

	for header, want := range map[string]string{
		"203.0.113.7":             "203.0.113.7",
		"198.51.100.9, 10.42.1.1": "198.51.100.9",
		"":                        "127.0.0.1",
	} {
		req, err := http.NewRequest(http.MethodGet, "http://"+ln.Addr().String()+"/ip", nil)
		require.NoError(t, err)
		if header != "" {
			req.Header.Set("X-Forwarded-For", header)
		}
		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		resp.Body.Close()
		assert.Equal(t, want, string(body), "X-Forwarded-For %q", header)
	}
}
