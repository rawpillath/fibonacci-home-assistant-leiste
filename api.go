package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

type Entity struct {
	ID          string `json:"entity_id"`
	State       string `json:"state"`
	LastUpdated string `json:"last_updated"`
	Attributes  struct {
		Name        string `json:"friendly_name"`
		Position    *int   `json:"current_position"`
		Features    int    `json:"supported_features"`
		DeviceClass string `json:"device_class"`
	} `json:"attributes"`
}

func (e Entity) Name() string {
	if s := strings.TrimSpace(e.Attributes.Name); s != "" {
		return s
	}
	_, name, ok := strings.Cut(e.ID, ".")
	if !ok {
		name = e.ID
	}
	return strings.ReplaceAll(name, "_", " ")
}

type API struct{ Base, Token string }

var client = &http.Client{
	Timeout:       7 * time.Second,
	Transport:     &http.Transport{DialContext: (&net.Dialer{Timeout: 4 * time.Second, KeepAlive: 30 * time.Second}).DialContext, IdleConnTimeout: 45 * time.Second, MaxIdleConnsPerHost: 2, TLSHandshakeTimeout: 5 * time.Second},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func baseURL(input string) (string, error) {
	input = strings.TrimSpace(input)
	if net.ParseIP(input) != nil {
		input = "http://" + net.JoinHostPort(input, "8123")
	} else if h, port, e := net.SplitHostPort(input); e == nil && net.ParseIP(h) != nil {
		input = "http://" + net.JoinHostPort(h, port)
	}
	u, e := url.Parse(input)
	if e != nil || u.Hostname() == "" || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return "", errors.New("Adresse mit http:// oder https:// eingeben.")
	}
	if u.Scheme == "http" {
		h := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
		ip := net.ParseIP(strings.Split(h, "%")[0])
		if !(h == "localhost" || strings.HasSuffix(h, ".local") || (ip != nil && (ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast()))) {
			return "", errors.New("Für externe Adressen bitte HTTPS verwenden.")
		}
	}
	u.Path = ""
	u.RawPath = ""
	u.RawQuery = ""
	u.Fragment = ""
	u.RawFragment = ""
	u.ForceQuery = false
	return u.String(), nil
}
func (a API) req(method, path string, data []byte) ([]byte, error) {
	return a.reqContext(context.Background(), method, path, data)
}
func (a API) reqContext(ctx context.Context, method, path string, data []byte) ([]byte, error) {
	rq, e := http.NewRequestWithContext(ctx, method, a.Base+path, bytes.NewReader(data))
	if e != nil {
		return nil, errors.New("Ungültige Adresse.")
	}
	rq.Header.Set("Authorization", "Bearer "+a.Token)
	rq.Header.Set("Accept", "application/json")
	if data != nil {
		rq.Header.Set("Content-Type", "application/json")
	}
	rsp, e := client.Do(rq)
	if e != nil {
		return nil, errors.New("Home Assistant nicht erreichbar. Adresse, WLAN oder HTTPS prüfen.")
	}
	defer rsp.Body.Close()
	switch {
	case rsp.StatusCode == 401 || rsp.StatusCode == 403:
		return nil, errors.New("Zugriff verweigert. Token und Berechtigungen prüfen.")
	case rsp.StatusCode >= 300 && rsp.StatusCode < 400:
		return nil, errors.New("Weiterleitung erkannt. Bitte die endgültige HA-Adresse verwenden.")
	case rsp.StatusCode != 200:
		return nil, fmt.Errorf("Home Assistant meldet HTTP %d.", rsp.StatusCode)
	}
	b, e := io.ReadAll(io.LimitReader(rsp.Body, 16<<20))
	if e != nil {
		return nil, errors.New("Antwort konnte nicht gelesen werden.")
	}
	return b, nil
}
func domain(id string) string {
	switch {
	case strings.HasPrefix(id, "switch.") && len(id) > 7:
		return "switch"
	case strings.HasPrefix(id, "light.") && len(id) > 6:
		return "light"
	case strings.HasPrefix(id, "cover.") && len(id) > 6:
		return "cover"
	}
	return ""
}
func (a API) list() ([]Entity, error) {
	b, e := a.req("GET", "/api/states", nil)
	if e != nil {
		return nil, e
	}
	var es []Entity
	if json.Unmarshal(b, &es) != nil || es == nil {
		return nil, errors.New("Keine gültige Home-Assistant-Antwort.")
	}
	filtered := es[:0]
	for _, e := range es {
		if supportedEntity(e) {
			filtered = append(filtered, e)
		}
	}
	sortEntities(filtered)
	return filtered, nil
}
func sortEntities(xs []Entity) {
	sort.Slice(xs, func(i, j int) bool {
		a, b := strings.ToLower(xs[i].Name()), strings.ToLower(xs[j].Name())
		if a == b {
			return xs[i].ID < xs[j].ID
		}
		return a < b
	})
}
func (a API) change(ent Entity) error {
	_, err := a.changeState(ent)
	return err
}
func (a API) changeState(ent Entity) (*Entity, error) {
	return a.changeStateContext(context.Background(), ent)
}
func (a API) changeStateContext(ctx context.Context, ent Entity) (*Entity, error) {
	d := domain(ent.ID)
	if (d != "switch" && d != "light") || (ent.State != "on" && ent.State != "off") {
		return nil, errors.New("Dieser Schalter ist gerade nicht verfügbar.")
	}
	op := "turn_on"
	if ent.State == "on" {
		op = "turn_off"
	}
	b, _ := json.Marshal(map[string]string{"entity_id": ent.ID})
	raw, e := a.reqContext(ctx, "POST", "/api/services/"+d+"/"+op, b)
	if e != nil {
		return nil, e
	}
	return serviceState(raw, ent.ID), nil
}
