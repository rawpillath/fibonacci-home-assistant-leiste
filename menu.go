package main

func glassAlpha(setup bool, overlay string, opaque bool) uintptr {
	if setup || opaque || (overlay != "" && overlay != "menu") {
		return 255
	}
	return 219
}

func orderedEntities(entities []Entity, order []string) []Entity {
	if len(order) == 0 {
		return entities
	}
	remaining := make(map[string]Entity, len(entities))
	for _, e := range entities {
		remaining[e.ID] = e
	}
	out := make([]Entity, 0, len(entities))
	for _, id := range order {
		if e, ok := remaining[id]; ok {
			out = append(out, e)
			delete(remaining, id)
		}
	}
	for _, e := range entities {
		if _, ok := remaining[e.ID]; ok {
			out = append(out, e)
			delete(remaining, e.ID)
		}
	}
	return out
}
func moveEntity(entities []Entity, order []string, id string, direction int) ([]string, int, bool) {
	if direction != 1 && direction != -1 {
		return order, 0, false
	}
	es := orderedEntities(entities, order)
	for i, e := range es {
		if e.ID != id {
			continue
		}
		dest := i + direction
		if dest < 0 || dest >= len(es) {
			return order, i, false
		}
		moved := make([]string, len(es))
		for j, e := range es {
			moved[j] = e.ID
		}
		moved[i], moved[dest] = moved[dest], moved[i]
		return moved, dest, true
	}
	return order, 0, false
}

func pinRequest(want bool) (uintptr, uintptr) {
	// HWND_TOPMOST and HWND_NOTOPMOST set the actual Windows extended style.
	order := ^uintptr(0)
	if !want {
		order = ^uintptr(1)
	}
	// Do not move, resize, activate the window, or affect owner window order.
	return order, 0x0001 | 0x0002 | 0x0010 | 0x0200
}

func placeEntity(entities []Entity, order []string, from, to string) ([]string, int, bool) {
	es := orderedEntities(entities, order)
	i, j := -1, -1
	ids := make([]string, len(es))
	for k, e := range es {
		ids[k] = e.ID
		if e.ID == from {
			i = k
		}
		if e.ID == to {
			j = k
		}
	}
	if i < 0 || j < 0 || i == j {
		return order, j, false
	}
	if i < j {
		copy(ids[i:j], ids[i+1:j+1])
	} else {
		copy(ids[j+1:i+1], ids[j:i])
	}
	ids[j] = from
	return ids, j, true
}
func visibleFirst(entities []Entity, order []string, hidden map[string]bool) []string {
	es := orderedEntities(entities, order)
	res := make([]string, 0, len(es))
	for _, e := range es {
		if !hidden[e.ID] {
			res = append(res, e.ID)
		}
	}
	for _, e := range es {
		if hidden[e.ID] {
			res = append(res, e.ID)
		}
	}
	return res
}

func layoutWidth(horizontal bool, custom int) int {
	if horizontal {
		if custom == 0 {
			return 436
		}
		return max(224, min(820, custom))
	}
	if custom == 0 {
		return 176
	}
	return max(124, min(258, custom))
}
func layoutSize(horizontal bool, custom, count int) (int, int) {
	w := layoutWidth(horizontal, custom)
	if horizontal {
		return w, 102
	}
	return w, 79 + min(5, max(2, count))*34
}
func horizontalCells(w int) (count, cellWidth int) {
	const pad, gap, minCell = 9, 6, 78
	count = max(1, (w-2*pad+gap)/(minCell+gap))
	cellWidth = max(1, (w-2*pad-(count-1)*gap)/count)
	return
}
