package plugin

import (
	"fmt"
	"testing"
	"time"

	"github.com/openbao/openbao/sdk/v2/logical"
)

// TestAsyncPollAllowsReviewerOverrides covers #170.
// An async poll must recheck the original template and
// return the reviewer-adjusted auth.
func TestAsyncPollAllowsReviewerOverrides(t *testing.T) {
	cases := []struct {
		name     string
		fields   map[string]interface{}
		wantTTL  time.Duration
		wantUses int
	}{
		{
			name:     "ttl override",
			fields:   map[string]interface{}{"ttl_seconds": 120},
			wantTTL:  120 * time.Second,
			wantUses: 0,
		},
		{
			name:     "force single use",
			fields:   map[string]interface{}{"force_single_use": true},
			wantTTL:  600 * time.Second,
			wantUses: 1,
		},
	}
	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b, s := testBackend(t)
			defer b.clean(t.Context())
			name := fmt.Sprintf("fake-async-override-%d", i)
			fake := registerRecording(t, name)
			configureFake(t, b, s, name, 30)
			resp := handle(t, b, s, logical.UpdateOperation, "login",
				map[string]interface{}{
					"agent_id": "agent-1", "reason": "x", "async": true,
				})
			if resp == nil || resp.IsError() {
				t.Fatalf("async login = %#v", resp)
			}
			requestID := resp.Data["request_id"].(string)
			pollToken := resp.Data["poll_token"].(string)
			req := waitCalled(t, fake)
			fields := map[string]interface{}{
				"request_id": requestID, "action": "approve",
				"action_token": req.ApproveBody["action_token"],
				"via":          "review",
			}
			for key, value := range tc.fields {
				fields[key] = value
			}
			callbackResp := handle(t, b, s, logical.UpdateOperation,
				"callback", fields)
			if callbackResp != nil && callbackResp.IsError() {
				t.Fatalf("callback = %#v, want approval", callbackResp)
			}
			poll := pollOnce(t, b, s, requestID, pollToken)
			if poll == nil || poll.IsError() {
				t.Fatalf("poll after reviewer override = %#v, want auth", poll)
			}
			if poll.Auth == nil {
				t.Fatalf("poll has no auth: %#v", poll)
			}
			if poll.Auth.TTL != tc.wantTTL {
				t.Fatalf("TTL = %v, want %v", poll.Auth.TTL, tc.wantTTL)
			}
			if poll.Auth.NumUses != tc.wantUses {
				t.Fatalf("NumUses = %d, want %d",
					poll.Auth.NumUses, tc.wantUses)
			}
		})
	}
}
