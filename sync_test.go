package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestSwitchConfirmationBeforeSlowAck(t *testing.T) {
	var writes, reads atomic.Int32
	changed := make(chan struct{})
	unblock := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "POST" && r.URL.Path == "/api/services/switch/turn_on":
			if writes.Add(1) != 1 {
				t.Error("unexpected duplicate command")
				return
			}
			b, _ := io.ReadAll(r.Body)
			if string(b) != `{"entity_id":"switch.test"}` {
				t.Errorf("unexpected target %s", b)
			}
			close(changed)
			<-unblock
			io.WriteString(w, `[]`)
		case r.Method == "GET" && r.URL.Path == "/api/states/switch.test":
			if reads.Add(1) == 1 {
				io.WriteString(w, `{"entity_id":"switch.test","state":"off"}`)
				return
			}
			select {
			case <-changed:
				io.WriteString(w, `{"entity_id":"switch.test","state":"on","last_updated":"2026-01-01T10:00:00.1+00:00"}`)
			default:
				io.WriteString(w, `{"entity_id":"switch.test","state":"off"}`)
			}
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()
	defer func() {
		select {
		case <-unblock:
		default:
			close(unblock)
		}
	}()
	observed := make(chan *Entity, 1)
	result := make(chan error, 1)
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	go func() {
		result <- (API{srv.URL, "test-placeholder"}).toggleAndObserve(ctx, Entity{ID: "switch.test", State: "off"}, func(e *Entity) { observed <- e })
	}()
	select {
	case got := <-observed:
		if got.State != "on" || got.ID != "switch.test" {
			t.Fatalf("incorrect status: %+v", got)
		}
	case <-ctx.Done():
		t.Fatal("did not confirm the real device state while the command response was still pending")
	}
	close(unblock)
	if err := <-result; err != nil {
		t.Fatal(err)
	}
	if writes.Load() != 1 || reads.Load() < 2 {
		t.Fatal("expected one command and a read-only follow-up")
	}
}

func TestSnapshotDoesNotRollBackLiveColor(t *testing.T) {
	old := Entity{ID: "switch.test", State: "off", LastUpdated: "2026-01-01T10:00:00+00:00"}
	now := Entity{ID: "switch.test", State: "on", LastUpdated: "2026-01-01T10:00:00.19Z"}
	extra := Entity{ID: "light.test", State: "on"}
	if got := mergeSnapshot([]Entity{now, extra}, []Entity{old}, true); len(got) != 2 || got[1].State != "on" {
		t.Fatalf("stale snapshot disposed of live status: %+v", got)
	}
	if got := liveEntity([]Entity{now}, liveUpdate{ID: old.ID, Entity: &old}); got[0].State != "on" {
		t.Fatal("stale push replaced a newer status")
	}
	old.LastUpdated = "2026-01-01T11:00:01+01:00"
	if got := mergeSnapshot([]Entity{now}, []Entity{old}, true); got[0].State != "off" {
		t.Fatal("read-only reconciliation did not apply newer server state")
	}
}
