package plugin

import (
	"fmt"
	"testing"
)

// TestPendingCapsIgnoreTerminalEntries covers #171.
// Terminal async entries stay for poll or grace. They
// must not count toward the per-source or per-agent caps.
func TestPendingCapsIgnoreTerminalEntries(t *testing.T) {
	for _, state := range []string{"denied", "expired", "approved"} {
		t.Run("source_"+state, func(t *testing.T) {
			store := newPendingStore()
			for i := 0; i < maxPendingPerSource; i++ {
				id := fmt.Sprintf("old-%d", i)
				store.entries[id] = &pendingEntry{
					id: id, async: true, state: state, decided: true,
					sourceAddr: "10.0.0.9",
				}
			}
			fresh := &pendingEntry{
				id: "new", state: "pending", sourceAddr: "10.0.0.9",
			}
			if !store.addBounded(fresh, 16) {
				t.Fatalf("%s entries blocked the per-source cap", state)
			}
		})
		t.Run("agent_"+state, func(t *testing.T) {
			store := newPendingStore()
			for i := 0; i < maxPendingPerAgent; i++ {
				id := fmt.Sprintf("old-%d", i)
				store.entries[id] = &pendingEntry{
					id: id, async: true, state: state, decided: true,
					agentName: "bot-1",
				}
			}
			fresh := &pendingEntry{
				id: "new", state: "pending", agentName: "bot-1",
			}
			if !store.addBounded(fresh, 16) {
				t.Fatalf("%s entries blocked the per-agent cap", state)
			}
		})
	}
}

// TestPendingCapsCountLiveEntries covers the live path.
// Pending entries still count toward both caps.
func TestPendingCapsCountLiveEntries(t *testing.T) {
	store := newPendingStore()
	for i := 0; i < maxPendingPerSource; i++ {
		id := fmt.Sprintf("old-%d", i)
		store.entries[id] = &pendingEntry{
			id: id, state: "pending", sourceAddr: "10.0.0.9",
		}
	}
	fresh := &pendingEntry{
		id: "new", state: "pending", sourceAddr: "10.0.0.9",
	}
	if store.addBounded(fresh, 16) {
		t.Fatal("live source entries did not count toward the cap")
	}

	store = newPendingStore()
	for i := 0; i < maxPendingPerAgent; i++ {
		id := fmt.Sprintf("old-%d", i)
		store.entries[id] = &pendingEntry{
			id: id, state: "pending", agentName: "bot-1",
		}
	}
	fresh = &pendingEntry{
		id: "new", state: "pending", agentName: "bot-1",
	}
	if store.addBounded(fresh, 16) {
		t.Fatal("live agent entries did not count toward the cap")
	}
}

// TestPendingGlobalCapCountsTerminalEntry covers the
// global cap. It still counts every stored entry.
func TestPendingGlobalCapCountsTerminalEntry(t *testing.T) {
	store := newPendingStore()
	store.entries["old"] = &pendingEntry{
		id: "old", async: true, state: "approved", decided: true,
	}
	fresh := &pendingEntry{id: "new", state: "pending"}
	if store.addBounded(fresh, 1) {
		t.Fatal("terminal approved entry did not count in the global cap")
	}
}
