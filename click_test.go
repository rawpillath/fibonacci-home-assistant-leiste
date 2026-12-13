package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestSwitchClickIntent(t *testing.T) {
	tile := switchTile{"light.demo", "off", rect{10, 10, 110, 40}}
	device := Entity{ID: tile.id, State: tile.state}
	start := point{20, 20}
	for _, name := range []string{
		"click", "release only", "outside", "drag along tile", "moved tile",
		"different device under cursor", "live state changed", "device disappeared",
		"cancelled or offline", "capture lost",
	} {
		t.Run(name, func(t *testing.T) {
			p := switchPress{tile, start}
			painted, ent, at, ready := tile, device, start, true
			switch name {
			case "release only", "capture lost":
				p = switchPress{}
			case "outside":
				at = point{9, 20}
			case "drag along tile":
				at = point{50, 20}
			case "moved tile":
				painted.bounds.L++
			case "different device under cursor":
				painted.id = "light.other"
			case "live state changed":
				ent.State = "on"
			case "device disappeared":
				ent = Entity{}
			case "cancelled or offline":
				ready = false
			}
			if got := p.release(painted, ent, at, 5, ready); got != (name == "click") {
				t.Fatalf("release allowed = %v", got)
			}
			if p.release(tile, device, start, 5, true) {
				t.Fatal("duplicate release must not send a command")
			}
		})
	}
}

func TestSwitchClickWithMockHomeAssistant(t *testing.T) {
	var posts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "GET" && r.URL.Path == "/api/states":
			io.WriteString(w, `[{"entity_id":"light.demo","state":"off","attributes":{"friendly_name":"Demo"}}]`)
		case r.Method == "POST" && r.URL.Path == "/api/services/light/turn_on":
			posts.Add(1)
			body, _ := io.ReadAll(r.Body)
			if string(body) != `{"entity_id":"light.demo"}` {
				t.Errorf("unexpected target payload: %s", body)
			}
			io.WriteString(w, `[]`)
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()
	a := API{srv.URL, "mock-test-token"}
	for i := 0; i < 10; i++ {
		ent, err := a.list()
		if err != nil || len(ent) != 1 {
			t.Fatalf("mock refresh: %v, %v", ent, err)
		}
	}
	e := Entity{ID: "light.demo", State: "off"}
	tile := switchTile{e.ID, e.State, rect{10, 10, 110, 40}}
	at := point{20, 20}
	press := switchPress{tile, at}
	click := func(at point) {
		if press.release(tile, e, at, 5, true) {
			if _, err := a.changeState(e); err != nil {
				t.Fatal(err)
			}
		}
	}
	click(point{20, 50})
	click(at)
	if posts.Load() != 0 {
		t.Fatal("refresh, cancelled click, or release alone sent a switch command")
	}
	press = switchPress{tile, at}
	click(at)
	click(at)
	if posts.Load() != 1 {
		t.Fatalf("expected exactly one command, got %d", posts.Load())
	}
}
