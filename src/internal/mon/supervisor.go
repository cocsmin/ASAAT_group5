package mon

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"
)

// Recovery of a frozen node (FC27 without restart, FC28).
//
// Docker's restart policy only restarts a container whose process exits. A frozen
// process (a deadlock, a hung call, a paused container) stays alive, so Docker does
// nothing. MON is the detector: it sees the death certificate, or the missing
// heartbeats, and asks the container supervisor to restart that container:
//   - a node that died and has not sent a new birth certificate after
//     timing.RestartAfter (a crashed container is back in about 1 s, so this is a
//     container that cannot restart by itself);
//   - a node that went silent (connected, but no heartbeat for 3 x T_hb).
// The restart is asked once per failure. The restarted station loads its last
// saved state like after a crash. The maintenance ticket of a silent node stays
// open: the restart brings the line back, Maintenance still checks the controller.
//
// Restarting a container is a job of the container platform, not of the factory (in a
// plant, for example, a Kubernetes liveness probe). In this setup the component control
// service (ctl) stands in for that platform supervisor, reached at SUPERVISOR_URL.
// Without it (the stack started without the demo profile) MON only logs that it
// could not restart the node, and the old escalation after 45 s applies.

// restartNode asks the supervisor to restart the container of a node.
func (m *Monitor) restartNode(node string) {
	if m.supervisor == "" {
		log.Printf("mon: %s needs a restart, but no supervisor is configured (SUPERVISOR_URL)", node)
		return
	}
	ctx, cancel := context.WithTimeout(m.Ctx, 40*time.Second)
	defer cancel()
	url := fmt.Sprintf("%s/components/%s/recover", strings.TrimRight(m.supervisor, "/"), strings.ToLower(node))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, nil)
	if err != nil {
		log.Printf("mon: restart %s: %v", node, err)
		return
	}
	r, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("mon: restart %s: supervisor not reachable: %v", node, err)
		return
	}
	r.Body.Close()
	if r.StatusCode >= 300 {
		log.Printf("mon: restart %s: supervisor answered %s", node, r.Status)
		return
	}
	log.Printf("mon: supervisor restarted %s", node)
}
