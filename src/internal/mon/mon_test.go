package mon

import (
	"context"
	"testing"

	"cakefactory/internal/model"
	"cakefactory/internal/node"
	"cakefactory/internal/sig"
	"cakefactory/internal/sparkplug"
	"cakefactory/internal/svc"
)

func TestTicketsGoToTheStationOfTheMachine(t *testing.T) {
	cases := map[string]string{
		"thm-bake-zone-2":     model.THMBake,
		"fin-wash-washer":     model.FINWash,
		"bat-mix-mixer":       model.BATMix,
		"bt-section-2":        model.BT,
		"thm-cool-controller": model.THMCool,
	}
	for machine, want := range cases {
		if got := nodeOf(machine, "fallback"); got != want {
			t.Errorf("nodeOf(%q) = %q, want %q", machine, got, want)
		}
	}
	if got := nodeOf("coffee-machine", model.PLMWh); got != model.PLMWh {
		t.Errorf("an unknown machine falls back to the node that reported it, got %q", got)
	}
}

func TestOnlyBirthAndHeartbeatCountAsAProofOfLife(t *testing.T) {
	topic := func(typ string) sparkplug.ParsedTopic {
		p, ok := sparkplug.ParseTopic(sparkplug.Topic(model.Group, typ, model.THMBake, ""))
		if !ok {
			t.Fatal("topic does not parse")
		}
		return p
	}
	hb := sparkplug.Payload{Metrics: sig.New(sig.Heartbeat, "uptime", int64(5)).Metrics()}
	ev := sparkplug.Payload{Metrics: sig.New(sig.Events, "code", "FC12").Metrics()}
	if !isHealth(topic(sparkplug.NBirth), sparkplug.Payload{}) {
		t.Error("a birth certificate proves the node is alive")
	}
	if !isHealth(topic(sparkplug.NData), hb) {
		t.Error("a heartbeat proves the node is alive")
	}
	if isHealth(topic(sparkplug.NData), ev) {
		t.Error("an event is not a heartbeat: a frozen node that still sends events must be found (FC28)")
	}
	if isHealth(topic(sparkplug.DData), hb) {
		t.Error("only node messages count")
	}
}

func offlineMonitor(t *testing.T) *Monitor {
	t.Helper()
	t.Setenv("OUTBOX_DIR", t.TempDir())
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	b := &svc.Base{ID: model.MON, Ctx: ctx, N: node.New(node.Config{ID: model.MON, Host: true})}
	m := &Monitor{Base: b, nodes: map[string]*NodeState{}, tickets: map[string]model.Ticket{}, silent: map[string]bool{}, haltNodes: map[string]bool{}}
	for _, id := range model.Nodes {
		if id != model.MON {
			m.nodes[id] = &NodeState{ID: id, Status: "unknown", Devices: map[string]DevState{}, Gauges: map[string]int64{}}
		}
	}
	return m
}

func birth(bd int64) sparkplug.Payload {
	return sparkplug.Payload{Metrics: []sparkplug.Metric{sparkplug.NewMetric("bdSeq", bd)}}
}

func TestFirstBirthAfterADeathCertificateReleasesTheSections(t *testing.T) {
	// The monitor restarts together with the stations: it sees the death certificate of the old
	// container before the first birth of the new one. The sections it halted must run again.
	m := offlineMonitor(t)
	m.haltNodes[model.THMDep] = true
	m.onBirth(m.nodes[model.THMDep], birth(1))
	if m.haltNodes[model.THMDep] {
		t.Fatal("a station that is back must not keep its band sections halted")
	}
	if m.nodes[model.THMDep].Status != "online" {
		t.Fatal("the station is online after its birth certificate")
	}
}

func TestRestartReleasesTheSectionsToo(t *testing.T) {
	m := offlineMonitor(t)
	m.onBirth(m.nodes[model.FINDpn], birth(1))
	m.haltNodes[model.FINDpn] = true
	m.nodes[model.FINDpn].Status = "dead"
	m.onBirth(m.nodes[model.FINDpn], birth(2))
	if m.haltNodes[model.FINDpn] || m.nodes[model.FINDpn].Restarts != 1 {
		t.Fatalf("restart: halted %v, restarts %d", m.haltNodes[model.FINDpn], m.nodes[model.FINDpn].Restarts)
	}
}

func TestSilentStationIsReleasedWhenTheSupervisorHasRestartedIt(t *testing.T) {
	// FC28: the controller stopped answering but kept its connection, so the watchdog marked it
	// silent before any death certificate. The supervisor restarts it: the broker sends the death
	// certificate of the old connection, then the new container sends its birth certificate. Its
	// sections must run again; before, they stayed halted for good, because the birth set the
	// status to "online" and the next heartbeat no longer saw a silent node (availability run
	// of 9 Dec: FIN-PAL froze, section 5 stayed halted and the line stopped for two hours).
	m := offlineMonitor(t)
	m.onBirth(m.nodes[model.FINPal], birth(1))
	m.nodes[model.FINPal].Status = "silent"
	m.silent[model.FINPal] = true
	m.haltNodeSections(model.FINPal, true)
	m.onDeath(m.nodes[model.FINPal])
	m.onBirth(m.nodes[model.FINPal], birth(2))
	if m.haltNodes[model.FINPal] {
		t.Fatal("a silent station that is back after a restart must not keep its band sections halted")
	}
	if m.silent[model.FINPal] {
		t.Fatal("a birth certificate ends the silence")
	}
	m.onHeartbeat(m.nodes[model.FINPal], sparkplug.Payload{})
	if m.haltNodes[model.FINPal] || m.nodes[model.FINPal].Status != "online" {
		t.Fatalf("after the first heartbeat: halted %v, status %s", m.haltNodes[model.FINPal], m.nodes[model.FINPal].Status)
	}
}

func TestStationThatWasNeverHaltedIsLeftAlone(t *testing.T) {
	m := offlineMonitor(t)
	m.onBirth(m.nodes[model.BATMix], birth(1))
	if len(m.haltNodes) != 0 {
		t.Fatalf("nothing to release: %v", m.haltNodes)
	}
}
