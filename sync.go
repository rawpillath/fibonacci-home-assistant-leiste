package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"time"
)

func wantedSwitchState(e Entity) string {
	switch e.State {
	case "off":
		return "on"
	case "on":
		return "off"
	}
	return ""
}

func (a API) readEntity(ctx context.Context, id string) (*Entity, error) {
	b, err := a.reqContext(ctx, http.MethodGet, "/api/states/"+url.PathEscape(id), nil)
	if err != nil {
		return nil, err
	}
	var e Entity
	if json.Unmarshal(b, &e) != nil || e.ID != id || !supportedEntity(e) {
		return nil, errors.New("Ungültiger Gerätestatus von Home Assistant.")
	}
	return &e, nil
}

// One physical command. Confirmations use GETs only, even when the acknowledgement is delayed.
func (a API) toggleAndObserve(ctx context.Context, e Entity, observe func(*Entity)) error {
	ctx, cancel := context.WithTimeout(ctx, 7*time.Second)
	defer cancel()
	type reply struct {
		state *Entity
		err   error
	}
	done := make(chan reply, 1)
	go func() { s, err := a.changeStateContext(ctx, e); done <- reply{s, err} }()
	wanted := wantedSwitchState(e)
	delay := time.NewTimer(160 * time.Millisecond)
	defer delay.Stop()
	sent := false
	confirmed := false
	var commandErr error
	for attempt := 0; attempt < 7; {
		select {
		case <-ctx.Done():
			if confirmed {
				return nil
			}
			return errors.New("Gerätestatus nicht bestätigt. Automatische Aktualisierung läuft weiter.")
		case r := <-done:
			sent = true
			commandErr = r.err
			if r.state != nil && r.state.State == wanted && wanted != "" {
				observe(r.state)
				return nil
			}
			if confirmed {
				return nil
			}
			if !delay.Stop() {
				select {
				case <-delay.C:
				default:
				}
			}
			delay.Reset(0)
		case <-delay.C:
			attempt++
			readCtx, stop := context.WithTimeout(ctx, 1200*time.Millisecond)
			found, err := a.readEntity(readCtx, e.ID)
			stop()
			if err == nil && found.State == wanted && wanted != "" {
				observe(found)
				confirmed = true
				// Keep the command guard until the in-flight write returns, but display the confirmed state now.
				if sent {
					return nil
				}
				continue
			}
			if attempt == 7 {
				if commandErr != nil {
					return commandErr
				}
				return errors.New("Gerätestatus nicht bestätigt. Automatische Aktualisierung läuft weiter.")
			}
			delay.Reset(450 * time.Millisecond)
		}
	}
	return commandErr
}

func olderState(next, current Entity) bool {
	n, ne := time.Parse(time.RFC3339Nano, next.LastUpdated)
	c, ce := time.Parse(time.RFC3339Nano, current.LastUpdated)
	return ne == nil && ce == nil && n.Before(c)
}

// A snapshot must not overwrite newer live or command confirmations already on-screen.
func mergeSnapshot(current, snapshot []Entity, concurrent bool) []Entity {
	before := make(map[string]Entity, len(current))
	for _, e := range current {
		before[e.ID] = e
	}
	merged := make([]Entity, 0, len(snapshot))
	for _, next := range snapshot {
		if cur, ok := before[next.ID]; ok {
			if olderState(next, cur) || concurrent && (next.LastUpdated == "" || cur.LastUpdated == "") {
				next = cur
			}
			delete(before, next.ID)
		}
		merged = append(merged, next)
	}
	if concurrent {
		for _, e := range before {
			merged = append(merged, e)
		}
	}
	sortEntities(merged)
	return merged
}
