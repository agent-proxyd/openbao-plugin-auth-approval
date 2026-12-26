package plugin

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestFallbackNotifierClientsRefuseRedirects covers #174.
// A nil HTTPClient uses the fallback client. It must not
// send a token or action body to a redirect target.
func TestFallbackNotifierClientsRefuseRedirects(t *testing.T) {
	for _, provider := range []string{"ntfy", "webhook"} {
		t.Run(provider, func(t *testing.T) {
			var secondCalled bool
			second := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					secondCalled = true
					w.WriteHeader(http.StatusOK)
				}))
			defer second.Close()
			first := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					http.Redirect(w, r, second.URL, http.StatusTemporaryRedirect)
				}))
			defer first.Close()
			cfg := map[string]interface{}{}
			if provider == "ntfy" {
				cfg["ntfy_url"] = first.URL
				cfg["ntfy_topic"] = "approvals"
				cfg["ntfy_token"] = "tk_secret"
			} else {
				cfg["webhook_url"] = first.URL
				cfg["webhook_token"] = "wh_secret"
			}
			n, err := NewNotifier(provider, NotifierDeps{
				Config: cfg,
			})
			if err != nil {
				t.Fatalf("NewNotifier(%q): %v", provider, err)
			}
			err = n.Send(context.Background(), testApprovalRequest())
			if err == nil {
				t.Fatal("Send accepted a 307 redirect")
			}
			if secondCalled {
				t.Fatal("redirect target received the request")
			}
		})
	}
}
