package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rohitgollarahalli/mcpx/internal/config"
)

// /health counts uptime from the process start, so a config reload (which
// builds a new health checker) must not reset it to zero (#298). The start
// time is moved two hours back instead of sleeping.
func TestHealthUptimeSurvivesReload(t *testing.T) {
	saved := processStart
	t.Cleanup(func() { processStart = saved })
	processStart = time.Now().Add(-2 * time.Hour)

	path := filepath.Join(t.TempDir(), "mcpx.yaml")
	const header = "listen: 127.0.0.1:8080\nauth:\n  enabled: false\n"
	writeConfig(t, path, header+"allowed_hosts: [\"a.example\"]\n")
	initial, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	rl := newTestReloader(t, initial)

	uptime := func(host string) string {
		t.Helper()
		r := httptest.NewRequest(http.MethodGet, "/health", nil)
		r.Host = host
		w := httptest.NewRecorder()
		rl.handler.ServeHTTP(w, r)
		var body struct {
			Uptime string `json:"uptime"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatalf("/health on %s: %v (status %d, body %q)", host, err, w.Code, w.Body.String())
		}
		return body.Uptime
	}

	if got := uptime("a.example"); !strings.HasPrefix(got, "2h ") {
		t.Fatalf("uptime before reload = %q, want about 2h", got)
	}

	writeConfig(t, path, header+"allowed_hosts: [\"b.example\"]\n")
	if err := rl.loadAndApply(path); err != nil {
		t.Fatalf("reload: %v", err)
	}
	if got := uptime("b.example"); !strings.HasPrefix(got, "2h ") {
		t.Fatalf("uptime after reload = %q, want about 2h (reload reset it)", got)
	}
}
