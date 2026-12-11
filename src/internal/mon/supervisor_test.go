package mon

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"cakefactory/internal/model"
	"cakefactory/internal/timing"
)

// A frozen station stays alive, so Docker never restarts it. MON must ask the supervisor to
// restart a node that died and did not come back by itself, and a node that went silent,
// once per failure; a node that has just died gets the time Docker needs first.
func TestFrozenStationsAreRestartedBySupervisor(t *testing.T) {
	var mu sync.Mutex
	asked := map[string]int{}
	sup := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		asked[r.URL.Path]++
		mu.Unlock()
	}))
	defer sup.Close()

	m := offlineMonitor(t)
	m.hb, m.supervisor = timing.Heartbeat, sup.URL
	now := time.Now()
	set := func(id, status string, at time.Time) {
		n := m.nodes[id]
		n.Status, n.deadAt, n.LastSeen = status, at, at
	}
	set(model.THMBake, "dead", now.Add(-timing.RestartAfter-time.Second))                      // frozen: not back by itself
	set(model.FINWrap, "online", now.Add(-timing.WatchdogMisses*timing.Heartbeat-time.Second)) // silent
	set(model.BATMix, "dead", now)                                                             // just crashed: Docker first
	go m.watchdog()

	want := []string{"/components/thm-bake/recover", "/components/fin-wrap/recover"}
	deadline := time.Now().Add(5 * time.Second)
	for {
		mu.Lock()
		done := asked[want[0]] == 1 && asked[want[1]] == 1
		mu.Unlock()
		if done || time.Now().After(deadline) {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	time.Sleep(1500 * time.Millisecond) // one more watchdog round: no second request
	mu.Lock()
	defer mu.Unlock()
	for _, p := range want {
		if asked[p] != 1 {
			t.Errorf("%s asked %d times, want once (all: %v)", p, asked[p], asked)
		}
	}
	if asked["/components/bat-mix/recover"] != 0 {
		t.Errorf("a node that died just now must get Docker's restart first: %v", asked)
	}
}
