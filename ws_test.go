package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestHomeAssistantLive(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/websocket" {
			t.Error("wrong route")
			w.WriteHeader(404)
			return
		}
		u := websocket.Upgrader{}
		c, e := u.Upgrade(w, r, nil)
		if e != nil {
			t.Error(e)
			return
		}
		defer c.Close()
		wr := func(data any) bool {
			if e = c.WriteJSON(data); e != nil {
				t.Error(e)
				return false
			}
			return true
		}
		if !wr(map[string]string{"type": "auth_required"}) {
			return
		}
		var a map[string]string
		if e = c.ReadJSON(&a); e != nil || a["type"] != "auth" || a["access_token"] != "dummy-ha-token" {
			t.Error("incorrect auth handshake")
			return
		}
		if !wr(map[string]string{"type": "auth_ok"}) {
			return
		}
		var sub struct {
			ID    int    `json:"id"`
			Type  string `json:"type"`
			Event string `json:"event_type"`
		}
		if e = c.ReadJSON(&sub); e != nil || sub.Type != "subscribe_events" || sub.Event != "state_changed" {
			t.Error("not subscribed to state changes")
			return
		}
		if !wr(map[string]any{"type": "result", "id": sub.ID, "success": true}) {
			return
		}
		for _, id := range []string{"sensor.no", "light.flur"} {
			if !wr(map[string]any{"type": "event", "id": sub.ID, "event": map[string]any{"event_type": "state_changed", "data": map[string]any{"entity_id": id, "new_state": map[string]any{"entity_id": id, "state": "on", "attributes": map[string]string{"friendly_name": "Flur"}}}}}) {
				return
			}
		}
		_, _, _ = c.ReadMessage()
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	ch := make(chan liveUpdate, 4)
	finished := make(chan error, 1)
	go func() { finished <- liveOnce(ctx, API{server.URL, "dummy-ha-token"}, func(v liveUpdate) { ch <- v }) }()
	next := func() liveUpdate {
		t.Helper()
		select {
		case v := <-ch:
			return v
		case e := <-finished:
			t.Fatalf("ended early: %v", e)
		case <-ctx.Done():
			t.Fatal("timed out")
		}
		return liveUpdate{}
	}
	if v := next(); !v.Connected || !v.ConnectionChange {
		t.Fatal(v)
	}
	v := next()
	if v.ID != "light.flur" || v.Entity == nil || v.Entity.State != "on" {
		t.Fatal(v)
	}
	cancel()
	select {
	case <-finished:
	case <-time.After(time.Second):
		t.Fatal("live socket did not close")
	}
	if end := <-ch; !end.ConnectionChange || end.Connected {
		t.Fatal(end)
	}
}
func TestLiveRefusesRedirect(t *testing.T) {
	was := make(chan bool, 1)
	dst := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { was <- true }))
	defer dst.Close()
	src := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, dst.URL, 302) }))
	defer src.Close()
	if e := liveOnce(context.Background(), API{src.URL, "mock"}, func(v liveUpdate) {}); e == nil {
		t.Fatal("redirect accepted")
	}
	select {
	case <-was:
		t.Fatal("redirect was followed")
	default:
	}
}
func TestStateAndAddress(t *testing.T) {
	n := Entity{ID: "light.test", State: "on", LastUpdated: "2026-12-13T04:15:00Z"}
	o := Entity{ID: n.ID, State: "off", LastUpdated: "2026-12-13T04:10:00Z"}
	es := liveEntity([]Entity{n}, liveUpdate{ID: n.ID, Entity: &o})
	if es[0].State != "on" {
		t.Fatal("outdated event overwrote state")
	}
	if len(liveEntity(es, liveUpdate{ID: n.ID})) != 0 {
		t.Fatal("deleted entity still present")
	}
	for ip, want := range map[string]string{"192.168.1.25": "http://192.168.1.25:8123", "192.168.1.25:8555": "http://192.168.1.25:8555", "fd00::8": "http://[fd00::8]:8123"} {
		if b, e := baseURL(ip); e != nil || b != want {
			t.Fatal(ip, b, e)
		}
	}
	for _, l := range locales[1:] {
		if tr(l.code, "Hilfe") == "Hilfe" || !strings.Contains(tr(l.code, "Home-Assistant-Adresse"), "Home Assistant") {
			t.Fatal(l)
		}
	}
}
