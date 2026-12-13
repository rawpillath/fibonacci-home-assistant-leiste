package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"time"

	"github.com/gorilla/websocket"
)

type liveUpdate struct {
	ID               string
	Entity           *Entity
	Connected        bool
	ConnectionChange bool
}

type haMessage struct {
	Type    string `json:"type"`
	ID      int    `json:"id"`
	Success bool   `json:"success"`
	Event   struct {
		Type string `json:"event_type"`
		Data struct {
			EntityID string  `json:"entity_id"`
			NewState *Entity `json:"new_state"`
		} `json:"data"`
	} `json:"event"`
}

func liveOnce(ctx context.Context, a API, out func(liveUpdate)) error {
	base, err := baseURL(a.Base)
	if err != nil {
		return err
	}
	u, err := url.Parse(base)
	if err != nil {
		return err
	}
	if u.Scheme == "https" {
		u.Scheme = "wss"
	} else {
		u.Scheme = "ws"
	}
	u.Path = "/api/websocket"
	d := websocket.Dialer{HandshakeTimeout: 6 * time.Second}
	c, r, err := d.DialContext(ctx, u.String(), nil)
	if err != nil {
		if r != nil && r.Body != nil {
			_ = r.Body.Close()
		}
		return err
	}
	defer c.Close()
	c.SetReadLimit(1 << 20)
	done := make(chan struct{})
	defer close(done)
	go func() {
		ticker := time.NewTicker(24 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				c.Close()
				return
			case <-done:
				return
			case <-ticker.C:
				if c.WriteControl(websocket.PingMessage, nil, time.Now().Add(4*time.Second)) != nil {
					c.Close()
					return
				}
			}
		}
	}()
	read := func() (haMessage, error) {
		var m haMessage
		_ = c.SetReadDeadline(time.Now().Add(65 * time.Second))
		err := c.ReadJSON(&m)
		return m, err
	}
	send := func(m any) error { _ = c.SetWriteDeadline(time.Now().Add(5 * time.Second)); return c.WriteJSON(m) }
	_ = c.SetReadDeadline(time.Now().Add(7 * time.Second))
	var m haMessage
	if err = c.ReadJSON(&m); err != nil || m.Type != "auth_required" {
		return errors.New("invalid opening")
	}
	if err = send(map[string]string{"type": "auth", "access_token": a.Token}); err != nil {
		return err
	}
	_ = c.SetReadDeadline(time.Now().Add(7 * time.Second))
	if err = c.ReadJSON(&m); err != nil || m.Type != "auth_ok" {
		return errors.New("authentication unavailable")
	}
	if err = send(map[string]any{"id": 1, "type": "subscribe_events", "event_type": "state_changed"}); err != nil {
		return err
	}
	_ = c.SetReadDeadline(time.Now().Add(7 * time.Second))
	if err = c.ReadJSON(&m); err != nil || m.Type != "result" || m.ID != 1 || !m.Success {
		return errors.New("subscription unavailable")
	}
	c.SetPongHandler(func(string) error { return c.SetReadDeadline(time.Now().Add(65 * time.Second)) })
	out(liveUpdate{Connected: true, ConnectionChange: true})
	defer out(liveUpdate{Connected: false, ConnectionChange: true})
	for ctx.Err() == nil {
		msg, e := read()
		if e != nil {
			return e
		}
		if msg.Type != "event" || msg.ID != 1 || msg.Event.Type != "state_changed" {
			continue
		}
		eID := msg.Event.Data.EntityID
		if domain(eID) == "" {
			continue
		}
		ns := msg.Event.Data.NewState
		if ns != nil && ns.ID != eID {
			continue
		}
		out(liveUpdate{ID: eID, Entity: ns})
	}
	return ctx.Err()
}
func follow(ctx context.Context, a API, out func(liveUpdate)) {
	delay := 3 * time.Second
	for ctx.Err() == nil {
		connected := false
		_ = liveOnce(ctx, a, func(e liveUpdate) {
			if e.Connected {
				connected = true
			}
			out(e)
		})
		if ctx.Err() != nil {
			return
		}
		if connected {
			delay = 3 * time.Second
		}
		t := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			t.Stop()
			return
		case <-t.C:
		}
		if !connected {
			delay = min(delay*2, 24*time.Second)
		}
	}
}
func liveEntity(es []Entity, up liveUpdate) []Entity {
	if up.Entity != nil && !supportedEntity(*up.Entity) {
		up.Entity = nil
	}
	for i, e := range es {
		if e.ID == up.ID {
			if up.Entity == nil {
				return append(es[:i], es[i+1:]...)
			}
			if up.Entity.LastUpdated != "" && e.LastUpdated != "" && up.Entity.LastUpdated < e.LastUpdated {
				return es
			}
			es[i] = *up.Entity
			if e.Name() != up.Entity.Name() {
				sortEntities(es)
			}
			return es
		}
	}
	if up.Entity != nil {
		es = append(es, *up.Entity)
		sortEntities(es)
	}
	return es
}
func serviceState(b []byte, id string) *Entity {
	var es []Entity
	if json.Unmarshal(b, &es) != nil {
		return nil
	}
	for i := range es {
		if es[i].ID == id {
			return &es[i]
		}
	}
	return nil
}
