package proxy_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/rohitgollarahalli/mcpx/internal/audit"
	"github.com/rohitgollarahalli/mcpx/internal/breaker"
	"github.com/rohitgollarahalli/mcpx/internal/config"
	"github.com/rohitgollarahalli/mcpx/internal/integrity"
	"github.com/rohitgollarahalli/mcpx/internal/metrics"
	"github.com/rohitgollarahalli/mcpx/internal/policy"
	"github.com/rohitgollarahalli/mcpx/internal/proxy"
	"github.com/rohitgollarahalli/mcpx/internal/stdio"
)

// stdioBreakerGateway is a gateway with one stdio server ("local", the test
// helper) behind a circuit breaker that opens after two failures.
func stdioBreakerGateway(t *testing.T, requestTimeout time.Duration) (*proxy.Gateway, *breaker.Manager) {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	cfg := &config.Config{Servers: []config.ServerConfig{{
		Name:           "local",
		Transport:      "stdio",
		Command:        exe,
		Env:            map[string]string{"MCPX_STDIO_HELPER": "1"},
		RequestTimeout: config.Duration(requestTimeout),
	}}}
	al, err := audit.New(config.AuditConfig{})
	if err != nil {
		t.Fatalf("audit.New: %v", err)
	}
	sm := stdio.NewManager()
	t.Cleanup(sm.CloseAll)
	bm := breaker.NewManager(breaker.Config{FailureThreshold: 2, Cooldown: time.Minute}, true)
	gw, err := proxy.New(cfg, policy.New(cfg.Servers, nil), al, integrity.NewStore(integrity.ModeOff), bm, sm, metrics.New(), nil)
	if err != nil {
		t.Fatalf("proxy.New: %v", err)
	}
	return gw, bm
}

func sleepCall(gw *proxy.Gateway, ctx context.Context, ms string) int {
	req := httptest.NewRequest(http.MethodPost, "/mcp/local/",
		strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"test/sleep","params":`+ms+`}`)).WithContext(ctx)
	rec := httptest.NewRecorder()
	gw.ServeHTTP(rec, req)
	return rec.Code
}

// #239: a client that disconnects during a stdio call is not a backend
// failure, however often it happens.
func TestStdioClientCancelDoesNotOpenTheCircuit(t *testing.T) {
	gw, bm := stdioBreakerGateway(t, 0)
	if code := sleepCall(gw, context.Background(), "0"); code != http.StatusOK {
		t.Fatalf("warm-up call = %d", code)
	}
	for i := 0; i < 4; i++ { // twice the failure threshold
		ctx, cancel := context.WithCancel(context.Background())
		time.AfterFunc(20*time.Millisecond, cancel)
		sleepCall(gw, ctx, "500")
		cancel()
	}
	if st := bm.Get("local").State(); st != breaker.StateClosed {
		t.Fatalf("breaker state = %v after clients left mid-call, want closed", st)
	}
	if code := sleepCall(gw, context.Background(), "0"); code != http.StatusOK {
		t.Fatalf("call after cancelled clients = %d, want 200", code)
	}
}

// The control: a backend that misses request_timeout still counts, so the
// circuit opens and the next call is refused without reaching it.
func TestStdioRequestTimeoutStillOpensTheCircuit(t *testing.T) {
	gw, bm := stdioBreakerGateway(t, 50*time.Millisecond)
	for i := 0; i < 2; i++ {
		if code := sleepCall(gw, context.Background(), "300"); code != http.StatusBadGateway {
			t.Fatalf("slow call %d = %d, want 502", i, code)
		}
	}
	if st := bm.Get("local").State(); st != breaker.StateOpen {
		t.Fatalf("breaker state = %v after two timeouts, want open", st)
	}
	if code := sleepCall(gw, context.Background(), "0"); code != http.StatusServiceUnavailable {
		t.Fatalf("call with an open circuit = %d, want 503", code)
	}
}
