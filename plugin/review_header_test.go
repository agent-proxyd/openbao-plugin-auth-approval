package plugin

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/openbao/openbao/sdk/v2/logical"
)

func checkReviewSecurityHeaders(t *testing.T, resp *logical.Response) {
	t.Helper()
	headers := http.Header(resp.Headers)
	if got := headers.Get("Cache-Control"); !strings.Contains(got, "no-store") {
		t.Fatalf("Cache-Control = %q, want no-store", got)
	}
	if got := headers.Get("Pragma"); !strings.Contains(got, "no-cache") {
		t.Fatalf("Pragma = %q, want no-cache", got)
	}
	csp := headers.Get("Content-Security-Policy")
	for _, want := range []string{
		"default-src 'none'",
		"style-src 'unsafe-inline'",
		"form-action 'self'",
		"frame-ancestors 'none'",
	} {
		if !strings.Contains(csp, want) {
			t.Fatalf("Content-Security-Policy = %q, want %q", csp, want)
		}
	}
	if got := headers.Get("X-Frame-Options"); got != "DENY" {
		t.Fatalf("X-Frame-Options = %q, want DENY", got)
	}
	if got := headers.Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("X-Content-Type-Options = %q, want nosniff", got)
	}
	if got := headers.Get("Referrer-Policy"); got != "no-referrer" {
		t.Fatalf("Referrer-Policy = %q, want no-referrer", got)
	}
}

// TestReviewResponseSecurityHeaders covers #175.
// The review page carries a capability token in its form.
// It must not be cacheable or framable.
func TestReviewResponseSecurityHeaders(t *testing.T) {
	b, s := testBackend(t)
	defer b.clean(t.Context())
	fake := registerRecording(t, "fake-review-headers")
	configureFake(t, b, s, "fake-review-headers", 30)
	out := startLoginData(b, s, map[string]interface{}{
		"agent_id": "agent-1", "reason": "x",
	})
	req := waitCalled(t, fake)
	parsed, err := url.Parse(req.ReviewURL)
	if err != nil {
		t.Fatalf("parse review URL: %v", err)
	}
	viewToken := parsed.Query().Get("view_token")
	resp := reviewGET(t, b, s, req.RequestID, viewToken)
	if resp.Data[logical.HTTPStatusCode] != 200 {
		t.Fatalf("review status = %v, want 200",
			resp.Data[logical.HTTPStatusCode])
	}
	checkReviewSecurityHeaders(t, resp)

	bad := reviewGET(t, b, s, req.RequestID, "wrong-token")
	if bad.Data[logical.HTTPStatusCode] != 404 {
		t.Fatalf("bad review status = %v, want 404",
			bad.Data[logical.HTTPStatusCode])
	}
	checkReviewSecurityHeaders(t, bad)

	handle(t, b, s, logical.UpdateOperation, "callback", map[string]interface{}{
		"request_id": req.RequestID, "action": "deny",
		"action_token": req.DenyBody["action_token"],
	})
	select {
	case <-out:
	case <-time.After(5 * time.Second):
		t.Fatal("login did not return")
	}
}
