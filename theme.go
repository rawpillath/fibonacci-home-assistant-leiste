package main

type colorOption struct {
	key, label string
	fallback   uint32
}

func colorRef(r, g, b uint32) uint32 { return r | g<<8 | b<<16 }

var options = []colorOption{
	{"on", "Kachel: An", colorRef(139, 229, 199)},
	{"off", "Kachel: Aus", colorRef(69, 60, 85)},
	{"cover", "Rollo-Füllung", colorRef(41, 110, 93)},
	{"tileText", "Kacheltext", colorRef(247, 242, 255)},
	{"background", "Hintergrund", colorRef(32, 26, 44)},
	{"panel", "Menüflächen", colorRef(40, 35, 54)},
	{"muted", "Menübuttons", colorRef(52, 45, 70)},
	{"text", "Haupttext", colorRef(247, 242, 255)},
	{"secondary", "Nebentext", colorRef(193, 184, 209)},
	{"accent", "Akzent", colorRef(199, 171, 255)},
	{"active", "Aktiv-Markierung", colorRef(149, 233, 206)},
	{"warning", "Warnungen", colorRef(247, 188, 121)},
}

func customColor(values map[string]uint32, key string) (uint32, bool) {
	v, ok := values[key]
	return v, ok && v <= 0xffffff
}
func themeColor(values map[string]uint32, item colorOption) uint32 {
	if v, ok := customColor(values, item.key); ok {
		return v
	}
	return item.fallback
}
func darkenRef(c uint32, steps int) uint32 {
	return colorRef(uint32(max(0, int(c&255)-steps)), uint32(max(0, int(c>>8&255)-steps)), uint32(max(0, int(c>>16&255)-steps)))
}
func readableInk(c uint32) uint32 {
	r, g, b := c&255, c>>8&255, c>>16&255
	if 299*r+587*g+114*b >= 145000 {
		return colorRef(18, 23, 26)
	}
	return colorRef(250, 248, 255)
}
