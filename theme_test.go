package main

import (
	"encoding/json"
	"testing"
)

func TestColorPreferencesAndIndependentStates(t *testing.T) {
	if themeColor(nil, options[0]) == themeColor(nil, options[1]) {
		t.Fatal("default on/off colors should differ")
	}
	const customOn = 0x000000
	const customOff = 0xffffff
	colors := map[string]uint32{"on": customOn, "off": customOff, "cover": 0x1000000}
	data, err := json.Marshal(colors)
	if err != nil {
		t.Fatal(err)
	}
	var saved map[string]uint32
	if err = json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	if themeColor(saved, options[0]) != customOn || themeColor(saved, options[1]) != customOff {
		t.Fatal("independent colors did not persist")
	}
	if themeColor(saved, options[2]) != options[2].fallback {
		t.Fatal("invalid color must fall back")
	}
	if readableInk(customOn) == readableInk(customOff) {
		t.Fatal("palette samples require contrasting text")
	}
	if darkenRef(colorRef(1, 20, 3), 9) != colorRef(0, 11, 0) {
		t.Fatal("background shading wrapped a color channel")
	}
}
