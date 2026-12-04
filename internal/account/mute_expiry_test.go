package account

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestExpiredMuteStateDoesNotBlockPool(t *testing.T) {
	p := &Pool{
		queue: []string{"expired"},
		mute: map[string]MuteState{
			"expired": {Muted: true, MutedUntil: time.Now().Add(-time.Hour)},
		},
	}
	if _, ok := p.MuteState("expired"); ok {
		t.Fatal("expired mute state must not be reported as active")
	}
	if p.AllMuted() {
		t.Fatal("expired mute state must not make the pool look fully muted")
	}
	if _, ok := p.EarliestMutedUntil(); ok {
		t.Fatal("expired mute state must not produce an earliest unmute time")
	}
	if p.isMutedLocked("expired") {
		t.Fatal("expired mute state must not block acquisition")
	}
}

func TestFutureMuteStateStillBlocksPool(t *testing.T) {
	until := time.Now().Add(time.Hour)
	p := &Pool{
		queue: []string{"muted"},
		mute: map[string]MuteState{
			"muted": {Muted: true, MutedUntil: until},
		},
	}
	if state, ok := p.MuteState("muted"); !ok || !state.MutedUntil.Equal(until) {
		t.Fatalf("future mute state must stay active: %#v ok=%v", state, ok)
	}
	if !p.AllMuted() {
		t.Fatal("future mute state must keep the pool fully muted")
	}
	if got, ok := p.EarliestMutedUntil(); !ok || !got.Equal(until) {
		t.Fatalf("earliest unmute=%v ok=%v want %v", got, ok, until)
	}
	if !p.isMutedLocked("muted") {
		t.Fatal("future mute state must block acquisition")
	}
}

func TestExpiredMuteStateDoesNotHideActiveAccount(t *testing.T) {
	future := time.Now().Add(time.Hour)
	p := &Pool{
		queue: []string{"expired", "muted"},
		mute: map[string]MuteState{
			"expired": {Muted: true, MutedUntil: time.Now().Add(-time.Minute)},
			"muted":   {Muted: true, MutedUntil: future},
		},
	}
	if p.AllMuted() {
		t.Fatal("one expired account must keep the pool available")
	}
	if got, ok := p.EarliestMutedUntil(); !ok || !got.Equal(future) {
		t.Fatalf("earliest unmute=%v ok=%v want %v", got, ok, future)
	}
}

func TestLoadMuteStateDropsExpiredEntries(t *testing.T) {
	path := filepath.Join(t.TempDir(), "account_health.json")
	raw := `{
		"expired": {"muted": true, "muted_until": "2020-01-01T00:00:00Z"},
		"active": {"muted": true, "muted_until": "2999-01-01T00:00:00Z"}
	}`
	if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
		t.Fatalf("write health file: %v", err)
	}
	p := &Pool{mutePath: path, mute: map[string]MuteState{}}
	p.loadMuteStateLocked()
	if _, ok := p.mute["expired"]; ok {
		t.Fatal("expired mute entry must be dropped on load")
	}
	if _, ok := p.mute["active"]; !ok {
		t.Fatal("active mute entry must be kept on load")
	}
}
