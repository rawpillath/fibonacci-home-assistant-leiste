package main

import (
	"reflect"
	"testing"
)

func TestGlassMenuSelection(t *testing.T) {
	if glassAlpha(false, "menu", true) != 255 || glassAlpha(false, "menu", false) != 219 || glassAlpha(false, "", false) != 219 {
		t.Fatal("menu and widget do not reflect the selected opacity")
	}
	if glassAlpha(true, "menu", false) != 255 || glassAlpha(false, "help", false) != 255 {
		t.Fatal("setup/help became translucent")
	}
}
func TestCustomDeviceOrdering(t *testing.T) {
	es := []Entity{{ID: "light.a"}, {ID: "light.b"}, {ID: "switch.c"}}
	order, n, ok := moveEntity(es, nil, "light.b", -1)
	if !ok || n != 0 || !reflect.DeepEqual(order, []string{"light.b", "light.a", "switch.c"}) {
		t.Fatal(order, n, ok)
	}
	current := []Entity{{ID: "light.a"}, {ID: "switch.c"}, {ID: "switch.new"}}
	list := orderedEntities(current, []string{"light.b", "switch.c", "switch.c", "light.a"})
	if len(list) != 3 || list[0].ID != "switch.c" || list[1].ID != "light.a" || list[2].ID != "switch.new" {
		t.Fatal(list)
	}
	if _, _, ok := moveEntity(es, order, "light.b", -1); ok {
		t.Fatal("first row moved beyond the list")
	}
	if _, _, ok := moveEntity(es, order, "switch.c", 1); ok {
		t.Fatal("last row moved beyond the list")
	}
}
func TestPinRequest(t *testing.T) {
	if insert, flags := pinRequest(true); insert != ^uintptr(0) || flags != 0x213 {
		t.Fatal(insert, flags)
	}
	if insert, flags := pinRequest(false); insert != ^uintptr(1) || flags != 0x213 {
		t.Fatal(insert, flags)
	}
}
func TestFreshLanguageChoice(t *testing.T) {
	if hasLanguage("") || hasLanguage("xx") || effectiveLanguage("") != "en" || effectiveLanguage("xx") != "en" {
		t.Fatal("new or invalid language should start in English with an explicit choice")
	}
	for _, l := range locales {
		if !hasLanguage(l.code) || effectiveLanguage(l.code) != l.code {
			t.Fatal("valid selection not preserved", l.code)
		}
	}
}
func TestDragPlacementAndVisibleFirst(t *testing.T) {
	es := []Entity{{ID: "light.a"}, {ID: "light.b"}, {ID: "switch.c"}, {ID: "switch.d"}}
	order, j, ok := placeEntity(es, nil, "light.a", "switch.c")
	if !ok || j != 2 || !reflect.DeepEqual(order, []string{"light.b", "switch.c", "light.a", "switch.d"}) {
		t.Fatal(order, j, ok)
	}
	order, j, ok = placeEntity(es, order, "switch.d", "light.b")
	if !ok || j != 0 || !reflect.DeepEqual(order, []string{"switch.d", "light.b", "switch.c", "light.a"}) {
		t.Fatal(order, j, ok)
	}
	if _, _, ok := placeEntity(es, order, "switch.old", "light.b"); ok {
		t.Fatal("removed device moved")
	}
	if _, _, ok := placeEntity(es, order, "light.b", "light.b"); ok {
		t.Fatal("self move changed selection")
	}
	got := visibleFirst(es, order, map[string]bool{"switch.d": true, "switch.c": true})
	if !reflect.DeepEqual(got, []string{"light.b", "light.a", "switch.d", "switch.c"}) {
		t.Fatal(got)
	}
}
func TestWidgetLayout(t *testing.T) {
	if w, h := layoutSize(false, 0, 9); w != 176 || h != 249 {
		t.Fatal(w, h)
	}
	if w, h := layoutSize(false, 80, 2); w != 124 || h != 147 {
		t.Fatal(w, h)
	}
	if w, h := layoutSize(true, 0, 9); w != 436 || h != 102 {
		t.Fatal(w, h)
	}
	if layoutWidth(true, 100) != 224 || layoutWidth(true, 1500) != 820 || layoutWidth(false, 500) != 258 {
		t.Fatal("width limits")
	}
	for w := 124; w <= 820; w++ {
		n, c := horizontalCells(w)
		if c < 78 || 18+n*c+(n-1)*6 > w {
			t.Fatal(w, n, c)
		}
	}
}
