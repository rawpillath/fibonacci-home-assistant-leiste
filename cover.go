package main

import (
	"encoding/json"
	"errors"
	"fmt"
)

const (
	coverCanOpen = 1 << iota
	coverCanClose
	coverCanPosition
)

func supportedEntity(e Entity) bool {
	d := domain(e.ID)
	if d == "cover" {
		// This widget is for window coverings, not doors, gates or awnings.
		switch e.Attributes.DeviceClass {
		case "", "blind", "curtain", "shade", "shutter":
			return true
		default:
			return false
		}
	}
	return d != ""
}

func coverAvailable(e Entity) bool {
	if domain(e.ID) != "cover" || !supportedEntity(e) {
		return false
	}
	switch e.State {
	case "open", "closed", "opening", "closing":
		return true
	}
	return false
}

func coverPosition(e Entity) (int, bool) {
	if !coverAvailable(e) {
		return 0, false
	}
	if p := e.Attributes.Position; p != nil && *p >= 0 && *p <= 100 {
		return *p, true
	}
	if e.State == "closed" {
		return 0, true
	}
	// "open" can mean partially open on position-capable hardware.
	if e.State == "open" && e.Attributes.Features&coverCanPosition == 0 {
		return 100, true
	}
	return 0, false
}

func coverOpenFromX(x, left, right int) int {
	span := right - left - 1
	if span <= 0 {
		return 100
	}
	offset := min(span, max(0, x-left))
	return 100 - (100*offset+span/2)/span
}

func coverButtonTarget(e Entity) (int, bool) {
	if !coverAvailable(e) || e.Attributes.Features&coverCanPosition != 0 {
		return 0, false
	}
	if e.State == "closed" && e.Attributes.Features&coverCanOpen != 0 {
		return 100, true
	}
	if e.State == "open" && e.Attributes.Features&coverCanClose != 0 {
		return 0, true
	}
	return 0, false
}

func coverService(e Entity, opened int) (string, []byte, error) {
	if !coverAvailable(e) || opened < 0 || opened > 100 {
		return "", nil, errors.New("Rollo gerade nicht verfügbar.")
	}
	f := e.Attributes.Features
	op := ""
	data := map[string]any{"entity_id": e.ID}
	switch {
	case opened == 100 && f&coverCanOpen != 0:
		op = "open_cover"
	case opened == 0 && f&coverCanClose != 0:
		op = "close_cover"
	case f&coverCanPosition != 0:
		op = "set_cover_position"
		data["position"] = opened
	default:
		return "", nil, errors.New("Diese Rolloposition wird nicht unterstützt.")
	}
	b, err := json.Marshal(data)
	return fmt.Sprintf("/api/services/cover/%s", op), b, err
}

func (a API) setCover(e Entity, opened int) (*Entity, error) {
	path, b, err := coverService(e, opened)
	if err != nil {
		return nil, err
	}
	raw, err := a.req("POST", path, b)
	if err != nil {
		return nil, err
	}
	return serviceState(raw, e.ID), nil
}
