package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func testCover(t *testing.T, data string) Entity {
	t.Helper()
	var e Entity
	if err := json.Unmarshal([]byte(data), &e); err != nil {
		t.Fatal(err)
	}
	return e
}

func TestCoverPositionAndDrag(t *testing.T) {
	e := testCover(t, `{"entity_id":"cover.example","state":"open","attributes":{"current_position":0,"supported_features":7,"device_class":"shutter"}}`)
	if p, ok := coverPosition(e); !ok || p != 0 {
		t.Fatalf("explicit 0: %d %v", p, ok)
	}
	e.Attributes.Position = nil
	if _, ok := coverPosition(e); ok {
		t.Fatal("partial position must not be invented")
	}
	e.State = "closed"
	if p, ok := coverPosition(e); !ok || p != 0 {
		t.Fatalf("closed: %d %v", p, ok)
	}
	e.State = "unavailable"
	if _, ok := coverPosition(e); ok {
		t.Fatal("unavailable must have no fill")
	}
	for _, tc := range []struct{ x, want int }{{-20, 100}, {10, 100}, {35, 75}, {60, 50}, {85, 25}, {110, 0}, {130, 0}} {
		if got := coverOpenFromX(tc.x, 10, 111); got != tc.want {
			t.Errorf("x=%d: %d != %d", tc.x, got, tc.want)
		}
	}
}

func TestCoverActionsAndFiltering(t *testing.T) {
	const accessible = `{"entity_id":"cover.sample","state":"open","attributes":{"friendly_name":"Demo cover","current_position":50,"supported_features":7,"device_class":"shutter"}}`
	const unwanted = `{"entity_id":"cover.garage","state":"open","attributes":{"device_class":"garage","supported_features":7}}`
	var calls []string
	var mu sync.Mutex
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-only" {
			t.Error("missing mock authentication")
		}
		if r.URL.Path == "/api/states" && r.Method == "GET" {
			fmt.Fprint(w, "["+accessible+","+unwanted+"]")
			return
		}
		if r.Method != "POST" {
			t.Errorf("unexpected method %s", r.Method)
		}
		var p struct {
			ID       string `json:"entity_id"`
			Position *int   `json:"position"`
		}
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil || p.ID != "cover.sample" {
			t.Errorf("payload %+v: %v", p, err)
		}
		if r.URL.Path == "/api/services/cover/set_cover_position" {
			if p.Position == nil || *p.Position != 25 {
				t.Errorf("must send 25%% open (75%% closed): %+v", p)
			}
		} else if p.Position != nil {
			t.Error("endpoint actions must not carry a position")
		}
		mu.Lock()
		calls = append(calls, r.URL.Path)
		mu.Unlock()
		fmt.Fprint(w, "["+accessible+"]")
	}))
	defer s.Close()
	a := API{s.URL, "test-only"}
	es, err := a.list()
	if err != nil || len(es) != 1 || es[0].ID != "cover.sample" {
		t.Fatalf("listing: %v %v", es, err)
	}
	for _, p := range []int{25, 100, 0} {
		state, err := a.setCover(es[0], p)
		if state == nil || err != nil {
			t.Fatalf("set %d: %v %v", p, state, err)
		}
	}
	mu.Lock()
	got := append([]string(nil), calls...)
	mu.Unlock()
	for i, op := range []string{"set_cover_position", "open_cover", "close_cover"} {
		if len(got) != 3 || got[i] != "/api/services/cover/"+op {
			t.Fatalf("calls: %v", got)
		}
	}
	g := testCover(t, unwanted)
	if _, err := a.setCover(g, 0); err == nil {
		t.Fatal("garage command allowed")
	}
	if err := a.change(es[0]); err == nil {
		t.Fatal("cover entered light/switch command path")
	}
	b := es[0]
	b.Attributes.Features = coverCanOpen | coverCanClose
	b.State = "closed"
	if p, ok := coverButtonTarget(b); !ok || p != 100 {
		t.Fatal("binary closed must offer open")
	}
	if _, err := a.setCover(b, 37); err == nil {
		t.Fatal("binary cover accepted partial position")
	}
	b.State = "opening"
	if _, ok := coverButtonTarget(b); ok {
		t.Fatal("binary moving cover accepted a click")
	}
	if len(liveEntity(es, liveUpdate{ID: g.ID, Entity: &g})) != 1 {
		t.Fatal("live garage was shown")
	}
	es = liveEntity(es, liveUpdate{ID: b.ID, Entity: &b})
	if es[0].State != "opening" {
		t.Fatal("live cover not updated")
	}
	e := testCover(t, `{"entity_id":"cover.set_only","state":"open","attributes":{"supported_features":4}}`)
	if path, _, err := coverService(e, 0); err != nil || path != "/api/services/cover/set_cover_position" {
		t.Fatalf("set-only end point %s %v", path, err)
	}
}

func TestCoverArrowReclickAndStop(t *testing.T) {
	e := testCover(t, `{"entity_id":"cover.example","state":"open","attributes":{"current_position":42,"supported_features":15,"device_class":"shutter"}}`)
	for _, c := range []struct {
		state                string
		target, recent, want int
		allowed              bool
	}{
		{"open", 100, -1, 100, true}, {"open", 0, -1, 0, true},
		{"opening", 100, -1, coverStop, true}, {"closing", 0, -1, coverStop, true},
		{"open", 100, 100, coverStop, true}, {"open", 0, 0, coverStop, true},
		{"opening", 0, 100, 0, true}, {"closing", 100, 0, 100, true},
		{"closed", 0, -1, 0, false}, {"unavailable", 0, -1, 0, false},
	} {
		e.State = c.state
		got, ok := coverArrowAction(e, c.target, c.recent)
		if got != c.want || ok != c.allowed {
			t.Errorf("%+v => %d,%v", c, got, ok)
		}
	}
	e.State = "closing"
	path, b, err := coverService(e, coverStop)
	if err != nil || path != "/api/services/cover/stop_cover" || string(b) != `{"entity_id":"cover.example"}` {
		t.Fatalf("Stop must target exactly the requested cover: %v %s %s", err, path, b)
	}
	e.Attributes.Features &^= coverCanStop
	if _, ok := coverArrowAction(e, 0, -1); ok {
		t.Fatal("must not offer Stop on unsupported covers")
	}
	if _, _, err := coverService(e, coverStop); err == nil {
		t.Fatal("unsupported Stop must not send a command")
	}
}
