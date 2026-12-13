package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLoginListAndSwitch(t *testing.T) {
	on := false
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test" {
			w.WriteHeader(401)
			return
		}
		switch r.URL.Path {
		case "/api/states":
			st := "off"
			if on {
				st = "on"
			}
			io.WriteString(w, `[{"entity_id":"sensor.test","state":"off"},{"entity_id":"switch.flur","state":"`+st+`","attributes":{"friendly_name":"Flur"}},{"entity_id":"light.bad","state":"off","attributes":{"friendly_name":"Bad"}}]`)
		case "/api/services/switch/turn_on", "/api/services/switch/turn_off":
			b, _ := io.ReadAll(r.Body)
			if r.Method != "POST" || string(b) != `{"entity_id":"switch.flur"}` {
				t.Error(string(b))
			}
			on = strings.HasSuffix(r.URL.Path, "turn_on")
			io.WriteString(w, "[]")
		default:
			w.WriteHeader(404)
		}
	}))
	defer s.Close()
	u, e := baseURL(s.URL + "/lovelace/start?foo=x")
	if e != nil || u != s.URL {
		t.Fatal(u, e)
	}
	a := API{u, "wrong"}
	if _, e = a.list(); e == nil {
		t.Fatal("missing auth failure")
	}
	a.Token = "test"
	es, e := a.list()
	if e != nil || len(es) != 2 || es[0].Name() != "Bad" || es[1].State != "off" {
		t.Fatal(es, e)
	}
	if e = a.change(es[1]); e != nil {
		t.Fatal(e)
	}
	es, e = a.list()
	if e != nil || es[1].State != "on" {
		t.Fatal(es, e)
	}
	if e = a.change(es[1]); e != nil {
		t.Fatal(e)
	}
	es, e = a.list()
	if e != nil || es[1].State != "off" {
		t.Fatal(es, e)
	}
	if e = a.change(Entity{ID: "switch.flur", State: "unavailable"}); e == nil {
		t.Fatal("unavailable switch accepted")
	}
}
func TestRedirectAndAddress(t *testing.T) {
	leaked := false
	dst := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { leaked = true }))
	defer dst.Close()
	src := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, dst.URL, 302) }))
	defer src.Close()
	if _, e := (API{src.URL, "test"}).list(); e == nil || leaked {
		t.Fatal("redirect followed")
	}
	for _, s := range []string{"http://example.org", "file:///tmp", "https://user:pass@homeassistant.local", "https://"} {
		if _, e := baseURL(s); e == nil {
			t.Fatal(s)
		}
	}
	if u, e := baseURL("http://homeassistant.local:8123/lovelace"); e != nil || u != "http://homeassistant.local:8123" {
		t.Fatal(u, e)
	}
}
