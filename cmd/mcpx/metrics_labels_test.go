package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/rohitgollarahalli/mcpx/internal/metrics"
)

func scrape(t *testing.T, mc *metrics.Collector) string {
	t.Helper()
	w := httptest.NewRecorder()
	mc.Handler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	return w.Body.String()
}

func TestMetricsMiddlewareLabelsBounded(t *testing.T) {
	mc := metrics.New()
	configured := map[string]bool{"fs": true}
	h := metricsMiddleware(mc, configured, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	for i := 0; i < 500; i++ {
		r := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/mcp/junk-%d/x", i), nil)
		r.Header.Set("X-MCP-Method", fmt.Sprintf("evil/%d", i))
		h.ServeHTTP(httptest.NewRecorder(), r)
	}
	r := httptest.NewRequest(http.MethodPost, "/mcp/fs", nil)
	r.Header.Set("X-MCP-Method", "tools/call")
	h.ServeHTTP(httptest.NewRecorder(), r)

	body := scrape(t, mc)
	if strings.Contains(body, "junk-") || strings.Contains(body, "evil/") {
		t.Fatalf("client-chosen label leaked into metrics:\n%s", body)
	}
	if n := strings.Count(body, "mcpx_requests_total{"); n != 2 {
		t.Fatalf("series = %d, want 2", n)
	}
	if !strings.Contains(body, `server="fs",method="tools/call"`) {
		t.Fatalf("configured server/known method lost:\n%s", body)
	}
	if !strings.Contains(body, `server="unknown",method="POST"`) {
		t.Fatalf("unknown values should fold to unknown/HTTP method:\n%s", body)
	}
}

func TestMetricLabelHelpers(t *testing.T) {
	cfg := map[string]bool{"fs": true}
	for path, want := range map[string]string{"/mcp/fs": "fs", "/mcp/fs/x": "fs", "/mcp/": "unknown", "/mcp": "unknown", "/mcp/FS": "unknown", "/health": "unknown"} {
		if got := metricServer(cfg, path); got != want {
			t.Errorf("metricServer(%q) = %q, want %q", path, got, want)
		}
	}
	r := httptest.NewRequest(http.MethodPost, "/mcp/fs", nil)
	r.Header.Set("X-MCP-Method", "tasks/get")
	if got := metricMethod(r, true); got != "tasks/get" {
		t.Errorf("tasks/get = %q", got)
	}
	if got := metricMethod(r, false); got != "POST" {
		t.Errorf("refused path must ignore the header, got %q", got)
	}
	r2 := httptest.NewRequest("BREW", "/mcp/fs", nil)
	if got := metricMethod(r2, true); got != "OTHER" {
		t.Errorf("odd HTTP method = %q", got)
	}
}

// The method label reads Mcp-Method, the header from the MCP specification
// (revision 2026-07-28), and falls back to the older X-MCP-Method. When
// Mcp-Method is sent it decides alone: a value that is not a known MCP method
// gives the HTTP method, so a client cannot create new series (#296).
func TestMetricMethodMcpMethodHeader(t *testing.T) {
	cases := []struct {
		name       string
		mcpMethod  string // Mcp-Method; "" = not sent
		xMCPMethod string // X-MCP-Method; "" = not sent
		want       string
	}{
		{"Mcp-Method known", "tools/list", "", "tools/list"},
		{"Mcp-Method unknown", "evil/1", "", "POST"},
		{"X-MCP-Method alone", "", "tools/call", "tools/call"},
		{"both sent, Mcp-Method wins", "tools/list", "tools/call", "tools/list"},
		{"Mcp-Method unknown beats X-MCP-Method", "evil/1", "tools/call", "POST"},
		{"neither", "", "", "POST"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "/mcp/fs", nil)
			if tc.mcpMethod != "" {
				r.Header.Set("Mcp-Method", tc.mcpMethod)
			}
			if tc.xMCPMethod != "" {
				r.Header.Set("X-MCP-Method", tc.xMCPMethod)
			}
			if got := metricMethod(r, true); got != tc.want {
				t.Errorf("metricMethod = %q, want %q", got, tc.want)
			}
			if got := metricMethod(r, false); got != "POST" {
				t.Errorf("useHeader=false must ignore both headers, got %q", got)
			}
		})
	}
}

// End to end through the middleware: a spec client sending Mcp-Method is
// counted under its MCP method, not as plain POST (#296).
func TestMetricsMiddlewareCountsMcpMethodHeader(t *testing.T) {
	mc := metrics.New()
	h := metricsMiddleware(mc, map[string]bool{"fs": true}, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	r := httptest.NewRequest(http.MethodPost, "/mcp/fs", nil)
	r.Header.Set("Mcp-Method", "tools/list")
	h.ServeHTTP(httptest.NewRecorder(), r)

	body := scrape(t, mc)
	if !strings.Contains(body, `server="fs",method="tools/list"`) {
		t.Fatalf("Mcp-Method request not labeled tools/list:\n%s", body)
	}
	if strings.Contains(body, `server="fs",method="POST"`) {
		t.Fatalf("Mcp-Method request counted as plain POST:\n%s", body)
	}
}
