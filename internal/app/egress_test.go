package app

import (
	"testing"
	"time"
	"tunvexa/internal/engine"
	"tunvexa/internal/ipdetect"
)

func TestEgressSessionAndAge(t *testing.T) {
	now := time.Now()
	st := engine.State{Phase: "Connected", ID: "one", ConnectedAt: now.Add(-time.Minute), Ports: engine.Ports{SOCKS: 10808, HTTP: 10809}}
	cache := &egress{st.ID, st.ConnectedAt, st.Ports, ipdetect.Report{IPv4: "8.8.8.8", Checked: now}}
	list := List{cached: cache}
	if list.Egress(st, true) != "8.8.8.8" || cache.valid(st, now.Add(5*time.Minute)) || cache.valid(st, now.Add(-time.Second)) {
		t.Fatal("egress lifetime")
	}
	for _, change := range []func(*engine.State){
		func(s *engine.State) { s.ID = "two" },
		func(s *engine.State) { s.Phase = "Reconnecting" },
		func(s *engine.State) { s.ConnectedAt = now },
		func(s *engine.State) { s.Ports.SOCKS++ },
		func(s *engine.State) { s.Ports.Authenticated = true },
	} {
		next := st
		change(&next)
		if list.Egress(next, false) != "" {
			t.Fatal("leaked stale egress")
		}
	}
	if _, e := (Store{Dir: t.TempDir()}).PublicIP(t.Context(), true, false); e == nil {
		t.Fatal("disconnected lookup")
	}
}
