package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var U = syscall.NewLazyDLL("user32.dll")
var G = syscall.NewLazyDLL("gdi32.dll")
var K = syscall.NewLazyDLL("kernel32.dll")
var C = syscall.NewLazyDLL("crypt32.dll")

type wc struct {
	Size, Style                        uint32
	Proc                               uintptr
	ClsExtra, WndExtra                 int32
	Instance, Icon, Cursor, Background uintptr
	Menu, Name                         *uint16
	Small                              uintptr
}
type message struct {
	HWND    uintptr
	Message uint32
	W, L    uintptr
	Time    uint32
	Pt      point
	Private uint32
}
type paint struct {
	DC              uintptr
	Erase           int32
	R               rect
	Restore, Update int32
	Reserved        [32]byte
}
type blob struct {
	N uint32
	P *byte
}

//go:uintptrescapes
func call(d *syscall.LazyDLL, n string, args ...uintptr) uintptr {
	r, _, _ := d.NewProc(n).Call(args...)
	return r
}
func ptr[T any](p *T) uintptr { return uintptr(unsafe.Pointer(p)) }
func wide(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(strings.ReplaceAll(s, "\x00", ""))
	return p
}
func wp(s string) uintptr        { return ptr(wide(s)) }
func num(i int) uintptr          { return uintptr(int64(i)) }
func rgb(r, g, b uint32) uintptr { return uintptr(r | g<<8 | b<<16) }
func DP(b []byte, encrypt bool) ([]byte, bool) {
	if len(b) == 0 {
		return nil, false
	}
	i := blob{uint32(len(b)), &b[0]}
	o := blob{}
	var ok uintptr
	if encrypt {
		ok = call(C, "CryptProtectData", ptr(&i), wp("Home Assistant Leiste"), 0, 0, 0, 1, ptr(&o))
	} else {
		ok = call(C, "CryptUnprotectData", ptr(&i), 0, 0, 0, 0, 1, ptr(&o))
	}
	runtime.KeepAlive(b)
	if ok == 0 || o.N == 0 || o.N > 16384 || o.P == nil {
		if o.P != nil {
			call(K, "LocalFree", ptr(o.P))
		}
		return nil, false
	}
	out := append([]byte(nil), unsafe.Slice(o.P, int(o.N))...)
	for i := range unsafe.Slice(o.P, int(o.N)) {
		unsafe.Slice(o.P, int(o.N))[i] = 0
	}
	call(K, "LocalFree", ptr(o.P))
	return out, true
}

type config struct {
	URL, Secret                    string
	Lang                           string
	Hidden                         map[string]bool
	Order                          []string
	Horizontal                     bool
	VerticalWidth, HorizontalWidth int
	X, Y                           int
	Position, Pinned, Opaque       bool
	Colors                         map[string]uint32 `json:",omitempty"`
}

var prefs = config{Pinned: true}
var demoOnly bool

func file() string {
	f, e := os.UserConfigDir()
	if e != nil {
		return ""
	}
	return filepath.Join(f, "HomeAssistantLeiste", "config.json")
}
func load() {
	f := file()
	if f == "" {
		return
	}
	b, e := os.ReadFile(f)
	if e == nil && len(b) < 512000 {
		var p config
		if json.Unmarshal(b, &p) == nil {
			prefs = p
		}
	}
}
func save() bool {
	if demoOnly {
		return true
	}
	f := file()
	if f == "" || os.MkdirAll(filepath.Dir(f), 0700) != nil {
		return false
	}
	b, e := json.Marshal(prefs)
	if e != nil {
		return false
	}
	tmp, e := os.CreateTemp(filepath.Dir(f), "cfg-")
	if e != nil {
		return false
	}
	defer os.Remove(tmp.Name())
	_, e = tmp.Write(b)
	ce := tmp.Close()
	return e == nil && ce == nil && os.Rename(tmp.Name(), f) == nil
}

type hit struct {
	R  rect
	ID int
}
type result struct {
	Items    []Entity
	State    *Entity
	API      API
	Err      error
	Mode     string
	Gen, Rev int
}

var W, Inst, Addr, Token uintptr
var brandIcon, appBigIcon, appSmallIcon uintptr
var width, height int
var active API
var entities []Entity
var boxes []hit
var setup = true
var demo, busy, online, positioning bool
var scale = 96
var page, chooserPage int
var overlay string
var pinActual bool
var pinNotice string
var accountSetup bool
var boxEntities = map[int]string{}
var switchTiles = map[int]switchTile{}
var switchDown switchPress
var pendingID, pendingDesired string
var coverMsg string
var status string
var res = make(chan result, 2)
var fBig, fBody, fSmall, fBold uintptr
var bg = rgb(23, 18, 35)
var panel = rgb(40, 35, 54)
var fg = rgb(247, 242, 255)
var ash = rgb(193, 184, 209)
var accent = rgb(199, 171, 255)
var muted = rgb(52, 45, 70)
var mint = rgb(149, 233, 206)
var amber = rgb(247, 188, 121)

func sc(v int) int { return (v*scale + 48) / 96 }
func rct(x, y, w, h int) rect {
	return rect{int32(sc(x)), int32(sc(y)), int32(sc(x + w)), int32(sc(y + h))}
}
func font(size, weight int) uintptr {
	return call(G, "CreateFontW", num(-sc(size)), 0, 0, 0, num(weight), 0, 0, 0, 1, 0, 0, 5, 0, wp("Segoe UI"))
}
func brush(col uintptr) uintptr { return call(G, "CreateSolidBrush", col) }
func solid(dc uintptr, r rect, col uintptr) {
	b := brush(col)
	call(U, "FillRect", dc, ptr(&r), b)
	call(G, "DeleteObject", b)
}
func round(dc uintptr, r rect, col uintptr, n int) {
	b := brush(col)
	ob := call(G, "SelectObject", dc, b)
	pen := call(G, "GetStockObject", 8)
	op := call(G, "SelectObject", dc, pen)
	call(G, "RoundRect", dc, num(int(r.L)), num(int(r.T)), num(int(r.R)), num(int(r.B)), num(sc(n)), num(sc(n)))
	call(G, "SelectObject", dc, op)
	call(G, "SelectObject", dc, ob)
	call(G, "DeleteObject", b)
}
func label(dc uintptr, r rect, s string, f, col uintptr, center bool) {
	if s == "" {
		return
	}
	o := call(G, "SelectObject", dc, f)
	call(G, "SetBkMode", dc, 1)
	call(G, "SetTextColor", dc, col)
	flag := uintptr(0x20 | 0x4 | 0x800 | 0x8000)
	if prefs.Lang == "ar" {
		flag |= 0x20000
		if !center {
			flag |= 2
		}
	}
	if center {
		flag |= 1
	}
	call(U, "DrawTextW", dc, wp(s), ^uintptr(0), ptr(&r), flag)
	call(G, "SelectObject", dc, o)
}
func button(dc uintptr, x, y, w, h int, s string, id int, c, ink uintptr) {
	r := rct(x, y, w, h)
	round(dc, r, c, 12)
	label(dc, r, s, fBold, ink, true)
	if id != 0 {
		boxes = append(boxes, hit{r, id})
	}
}

const rowStep = 34

type coverDragState struct {
	id              string
	tile            rect
	start, opened   int
	moved, position bool
}

var coverDrag coverDragState

type arrowTarget struct {
	id     string
	target int
	bounds rect
}
type arrowPress struct {
	target arrowTarget
	start  point
}
type coverMotion struct {
	target    int
	ends      time.Time
	sawMoving bool
	stopping  bool
}

var coverArrows = map[int]arrowTarget{}

type reorderTap struct {
	id        string
	direction int
}

var reorderButtons = map[int]reorderTap{}
var heldArrow arrowPress
var motion = map[string]coverMotion{}
var queuedCoverStop string

func drawCover(dc uintptr, tile rect, e Entity, id int) {
	opened, known := coverPosition(e)
	if coverDrag.id == e.ID && coverDrag.moved && coverDrag.position {
		opened, known = coverDrag.opened, true
	}
	base, ink := swatch(1), tileInk(1, fg)
	if !coverAvailable(e) {
		base, ink = panel, ash
	}
	round(dc, tile, base, 12)
	value := "–"
	if known {
		closed := 100 - opened
		value = itoa(closed) + "%"
		if closed > 0 {
			if saved := call(G, "SaveDC", dc); saved != 0 {
				right := int(tile.L) + (int(tile.R-tile.L)*closed)/100
				call(G, "IntersectClipRect", dc, num(int(tile.L)), num(int(tile.T)), num(right), num(int(tile.B)))
				round(dc, tile, swatch(2), 12)
				call(G, "RestoreDC", dc, saved)
			}
		}
	}
	if !known && (pendingID == e.ID || coverDirection(e) >= 0) {
		value = "…"
	}
	a, b := tile, tile
	if int(tile.R-tile.L) < sc(90) {
		a.B = a.T + int32(sc(14))
		b.T = a.B
		label(dc, a, e.Name(), fSmall, ink, true)
		label(dc, b, value, fSmall, ink, true)
	} else {
		a.L += int32(sc(8))
		a.R -= int32(sc(47))
		b.L = a.R
		b.R -= int32(sc(5))
		label(dc, a, e.Name(), fBold, ink, false)
		label(dc, b, value, fSmall, ink, true)
	}
	if id != 0 {
		boxes = append(boxes, hit{tile, id})
	}
}

func drawLogo(dc uintptr, x, y, size int) bool {
	if brandIcon == 0 {
		return false
	}
	return call(U, "DrawIconEx", dc, num(sc(x)), num(sc(y)), brandIcon, num(sc(size)), num(sc(size)), 0, 0, 3) != 0
}

func shown() []Entity {
	es := make([]Entity, 0, len(entities))
	for _, e := range orderedEntities(entities, prefs.Order) {
		if !prefs.Hidden[e.ID] {
			es = append(es, e)
		}
	}
	return es
}
func pageSize() int {
	if prefs.Horizontal {
		n, _ := horizontalCells(width)
		return n
	}
	return max(1, min(5, (height-79)/rowStep))
}

const deviceRowTop = 114
const deviceRowStep = 37

func chooserSize() int { return max(1, min(7, (height-146)/deviceRowStep)) }
func bgGlass(dc uintptr) {
	for i := 0; i < 12; i++ {
		y := i * height / 12
		end := (i + 1) * height / 12
		solid(dc, rct(0, y, width, end-y+1), uintptr(darkenRef(uint32(swatch(4)), i)))
	}
}
func translated(s string) string { return tr(effectiveLanguage(prefs.Lang), s) }
func txt(dc uintptr, r rect, s string, f, c uintptr, center bool) {
	label(dc, r, translated(s), f, c, center)
}
func paragraph(dc uintptr, r rect, s string, col uintptr) {
	old := call(G, "SelectObject", dc, fSmall)
	call(G, "SetBkMode", dc, 1)
	call(G, "SetTextColor", dc, col)
	flags := uintptr(0x10 | 0x800)
	if prefs.Lang == "ar" {
		flags |= 0x20000 | 2
	}
	call(U, "DrawTextW", dc, wp(translated(s)), ^uintptr(0), ptr(&r), flags)
	call(G, "SelectObject", dc, old)
}
func rowBtn(dc uintptr, x, y, w, h int, text string, id int, c, ink uintptr) {
	button(dc, x, y, w, h, translated(text), id, c, ink)
}
func markTitle(dc uintptr, title string) {
	txt(dc, rct(14, 9, width-110, 31), title, fBig, fg, false)
	rowBtn(dc, width-93, 10, 79, 27, "Zurück", 11, muted, fg)
}
func drawPanel(dc uintptr) {
	switch overlay {
	case "menu":
		markTitle(dc, "Menü")
		rowBtn(dc, 14, 54, width-28, 34, "Geräte sortieren und auswählen", 12, panel, fg)
		rowBtn(dc, 14, 94, width-28, 34, "Login", 3, panel, fg)
		rowBtn(dc, 14, 134, width-28, 34, "Sprache", 13, panel, fg)
		rowBtn(dc, 14, 174, width-28, 34, "Hilfe", 14, panel, fg)
		p := "Oben fixieren"
		pc, pi := muted, fg
		if pinActual {
			p = "Fixierung lösen"
			pc, pi = accent, bg
		}
		rowBtn(dc, 14, 214, width-28, 34, p, 4, pc, pi)
		span := (width - 34) / 2
		clearBg, clearInk, denseBg, denseInk := accent, bg, muted, fg
		if prefs.Opaque {
			clearBg, clearInk, denseBg, denseInk = muted, fg, accent, bg
		}
		rowBtn(dc, 14, 254, span, 34, "Durchsichtig", 9, clearBg, clearInk)
		rowBtn(dc, 20+span, 254, span, 34, "Deckend", 19, denseBg, denseInk)
		rowBtn(dc, 14, 294, width-28, 34, "Aktualisieren", 5, muted, fg)
		rowBtn(dc, 14, 334, width-28, 34, "Layout und Breite", 21, panel, fg)
		rowBtn(dc, 14, 374, width-28, 34, "Farben anpassen", 27, panel, fg)
		if pinNotice != "" {
			paragraph(dc, rct(14, 415, width-28, 37), pinNotice, amber)
		}
	case "colors":
		markTitle(dc, "Farben anpassen")
		for i, o := range options {
			w := (width - 36) / 2
			x, y := 14+(i%2)*(w+8), 55+(i/2)*41
			c := swatch(i)
			rowBtn(dc, x, y, w, 34, o.label, 400+i, c, uintptr(readableInk(uint32(c))))
		}
		rowBtn(dc, 14, 309, width-28, 34, "Standardfarben", 28, panel, fg)
	case "layout":
		markTitle(dc, "Layout und Breite")
		txt(dc, rct(14, 49, width-28, 24), "Ausrichtung", fBold, fg, false)
		span := (width - 34) / 2
		v, vi, h, hi := accent, bg, muted, fg
		if prefs.Horizontal {
			v, vi, h, hi = muted, fg, accent, bg
		}
		rowBtn(dc, 14, 78, span, 33, "Vertikal", 22, v, vi)
		rowBtn(dc, 20+span, 78, span, 33, "Horizontal", 23, h, hi)
		txt(dc, rct(14, 122, width-28, 24), "Breite", fBold, fg, false)
		w := wantedWidth()
		label(dc, rct(14, 150, width-28, 24), itoa(w)+" px", fBold, accent, true)
		rowBtn(dc, 14, 183, span, 33, "Schmaler", 24, muted, fg)
		rowBtn(dc, 20+span, 183, span, 33, "Breiter", 25, muted, fg)
		rowBtn(dc, 14, 225, width-28, 34, "Standard wiederherstellen", 26, panel, fg)
	case "account":
		markTitle(dc, "Login")
		signed := active.Base != "" && !demo
		title := "Kein Konto verbunden."
		if signed {
			title = "Sie sind bereits eingeloggt."
		}
		txt(dc, rct(16, 54, width-32, 32), title, fBold, fg, false)
		if signed {
			label(dc, rct(16, 84, width-32, 28), active.Base, fSmall, accent, false)
			if loginSaved {
				txt(dc, rct(16, 116, width-32, 25), "Anmeldung gespeichert.", fSmall, mint, false)
			}
			paragraph(dc, rct(16, 152, width-32, 45), "Der aktuelle Login bleibt erhalten, bis eine neue Verbindung funktioniert.", ash)
		}
		if status != "" {
			paragraph(dc, rct(16, 205, width-32, 44), status, amber)
		}
		op := "Einrichtung öffnen"
		if signed {
			op = "Verbindung ändern"
		}
		if !demoOnly {
			rowBtn(dc, 16, height-49, width-32, 34, op, 15, accent, bg)
		}
	case "help":
		markTitle(dc, "IP und Token einrichten")
		paragraph(dc, rct(16, 60, width-32, 67), "1. Öffne Home Assistant im Browser. Falls .local nicht funktioniert, nutze die IP aus deinem Router oder die Adresse, die du sonst verwendest.", fg)
		paragraph(dc, rct(16, 132, width-32, 65), "2. Klicke unten links auf dein Profil, dann auf Sicherheit. Scrolle zu Langlebige Zugriffstoken.", fg)
		paragraph(dc, rct(16, 202, width-32, 68), "3. Erstelle einen Token, z. B. „Quick Bar“. Kopiere ihn direkt in dieses Programm. Der Token wird nur einmal angezeigt.", fg)
		paragraph(dc, rct(16, 280, width-32, 48), "Token wie ein Passwort behandeln und nicht teilen.", amber)
		paragraph(dc, rct(16, 333, width-32, 69), "Rollos: Kachel nach links oder rechts ziehen. Leer ist offen, voll ist zu. Loslassen zum Fahren.", fg)

	case "lang", "welcome":
		y := 52
		if overlay == "welcome" {
			label(dc, rct(16, 12, width-57, 31), "Choose your language", fBig, fg, false)
			label(dc, rct(16, 48, width-32, 23), "Select a language to continue.", fSmall, ash, false)
			rowBtn(dc, width-38, 14, 25, 26, "×", 8, muted, fg)
			y = 80
		} else {
			markTitle(dc, "Sprache")
		}
		for i, l := range locales {
			col, ink := panel, fg
			if effectiveLanguage(prefs.Lang) == l.code {
				col, ink = accent, bg
			}
			button(dc, 14, y+i*42, width-28, 34, l.name, 30+i, col, ink)
		}
	case "devices":
		markTitle(dc, "Geräte sortieren")
		paragraph(dc, rct(14, 49, width-28, 32), "Mit ↑ und ↓ oder Ziehen sortieren. Name: ein- oder ausblenden.", ash)
		rowBtn(dc, 14, 80, width-28, 29, "Eingeblendete nach oben", 20, accent, bg)
		es := orderedEntities(entities, prefs.Order)
		n := chooserSize()
		chooserPage = min(chooserPage, max(0, len(es)-n))
		if len(es) == 0 {
			txt(dc, rct(14, 113, width-28, 28), "Keine Geräte gefunden.", fSmall, ash, true)
		}
		for i := 0; i < n && i+chooserPage < len(es); i++ {
			j := i + chooserPage
			e := es[j]
			y := deviceRowTop + i*deviceRowStep
			tile := rct(14, y, width-28, 32)
			fill := panel
			if drag.active && drag.source == e.ID {
				fill = muted
			}
			round(dc, tile, fill, 10)
			if drag.active && drag.target == e.ID && drag.source != e.ID {
				stripeY := y
				if dragDown(es, drag.source, e.ID) {
					stripeY = y + 31
				}
				solid(dc, rct(15, stripeY, width-30, 2), accent)
			}
			check := "○"
			col := ash
			if !prefs.Hidden[e.ID] {
				check = "✓"
				col = mint
			}
			label(dc, rct(20, y, 28, 32), check, fBold, col, true)
			label(dc, rct(54, y, width-158, 32), e.Name(), fBody, fg, false)
			label(dc, rct(width-100, y, 23, 32), "⠿", fBold, ash, true)
			selectID := 100000 + j
			boxes = append(boxes, hit{rct(14, y, width-91, 32), selectID})
			for k, dir := range []int{-1, 1} {
				id := 0
				if j+dir >= 0 && j+dir < len(es) {
					id = 300000 + 2*i + k
					reorderButtons[id] = reorderTap{e.ID, dir}
				}
				arrow := "↑"
				if dir == 1 {
					arrow = "↓"
				}
				ink := fg
				if id == 0 {
					ink = ash
				}
				rowBtn(dc, width-74+k*30, y+1, 28, 30, arrow, id, muted, ink)
			}
			boxEntities[selectID] = e.ID
		}
		drawDragGhost(dc, es)
		up, down := 0, 0
		if chooserPage > 0 {
			up = 6
		}
		if chooserPage+n < len(es) {
			down = 7
		}
		y := height - 35
		rowBtn(dc, 14, y, 32, 25, "‹", up, muted, fg)
		rowBtn(dc, 51, y, 70, 25, "Alle", 16, panel, fg)
		rowBtn(dc, width-121, y, 70, 25, "Keine", 17, panel, fg)
		rowBtn(dc, width-46, y, 32, 25, "›", down, muted, fg)
	}
}
func draw(dc uintptr) {
	boxes = nil
	clear(boxEntities)
	clear(switchTiles)
	clear(coverArrows)
	clear(reorderButtons)
	bgGlass(dc)
	if overlay != "" {
		drawPanel(dc)
		return
	}
	if setup {
		if !drawLogo(dc, 18, 15, 40) {
			round(dc, rct(17, 16, 42, 38), accent, 12)
			label(dc, rct(17, 16, 42, 38), "F", fBold, bg, true)
		}
		label(dc, rct(69, 13, 190, 32), "Home Assistant Quick Bar", fBold, fg, false)
		if accountSetup {
			rowBtn(dc, width-177, 14, 79, 30, "Sprache", 13, muted, fg)
			rowBtn(dc, width-93, 14, 79, 30, "Zurück", 18, muted, fg)
		} else {
			rowBtn(dc, width-125, 14, 82, 30, "Sprache", 13, muted, fg)
			rowBtn(dc, width-38, 14, 25, 30, "×", 8, muted, fg)
		}
		txt(dc, rct(20, 66, width-40, 25), "Home-Assistant-Adresse", fBold, fg, false)
		round(dc, rct(18, 96, width-36, 34), panel, 10)
		paragraph(dc, rct(20, 140, width-40, 36), "Wenn die Adresse nicht funktioniert, bitte die IP deines Home Assistant eingeben.", fg)
		txt(dc, rct(20, 176, width-40, 22), "Beispiel: 192.168.1.25 oder http://192.168.1.25:8123", fSmall, ash, false)
		txt(dc, rct(20, 209, width-40, 24), "Langlebiger Zugriffstoken", fBold, fg, false)
		round(dc, rct(18, 237, width-36, 34), panel, 10)
		rowBtn(dc, 19, 282, width-38, 32, "Token erstellen: Hilfe öffnen", 14, muted, fg)
		paragraph(dc, rct(20, 323, width-40, 34), "Der Token wird verschlüsselt auf diesem PC gespeichert.", ash)
		text, id := "Verbinden", 1
		if busy {
			text, id = "Verbindung läuft …", 0
		}
		rowBtn(dc, 18, 363, 235, 37, text, id, accent, bg)
		lab, did := "Demo ansehen", 2
		if accountSetup {
			lab, did = "Zurück", 18
		}
		if busy {
			did = 0
		}
		rowBtn(dc, 262, 363, width-280, 37, lab, did, muted, fg)
		if status != "" {
			paragraph(dc, rct(19, 410, width-38, 31), status, amber)
		}
		return
	}
	name, ink := "Offline", amber
	if online {
		name, ink = "Verbunden", mint
	}
	if socketOnline {
		name, ink = "Live", mint
	}
	if demo {
		name, ink = "Demo", accent
	}
	headerX := 12
	if drawLogo(dc, 11, 6, 18) {
		headerX = 33
	}
	txt(dc, rct(headerX, 3, min(93-(headerX-12), width-58-headerX), 24), "Zuhause", fBold, fg, false)
	if pinActual {
		label(dc, rct(min(105, width-66), 5, 13, 19), "◆", fSmall, accent, true)
	}
	round(dc, rct(13, 31, 6, 6), ink, 6)
	txt(dc, rct(23, 24, min(112, width-73), 20), name, fSmall, ash, false)
	rowBtn(dc, width-51, 10, 23, 25, "≡", 10, muted, fg)
	rowBtn(dc, width-26, 10, 21, 25, "×", 8, muted, fg)
	es := shown()
	n := pageSize()
	page = min(page, max(0, len(es)-n))
	if len(es) == 0 {
		b := "Keine Geräte ausgewählt."
		if len(entities) == 0 {
			b = "Keine Geräte gefunden."
		}
		paragraph(dc, rct(13, 48, width-26, 40), b, ash)
	} else {
		for j := 0; j < n && page+j < len(es); j++ {
			e := es[page+j]
			y := 46 + j*rowStep
			col, ink, id := swatch(1), tileInk(1, fg), 0
			if e.State == "on" {
				col = swatch(0)
				ink = tileInk(0, rgb(20, 46, 43))
			}
			if e.State != "off" && e.State != "on" {
				col, ink = panel, ash
			}
			if (online || demo) && pendingID == "" && (e.State == "on" || e.State == "off") {
				id = 1000 + page + j
			}
			name := e.Name()
			if pendingID == e.ID && (pendingDesired == "" || pendingDesired != e.State) {
				name += " …"
			}
			x, w := 9, width-18
			if prefs.Horizontal {
				_, c := horizontalCells(width)
				x = 9 + j*(c+6)
				y = 44
				w = c
			}
			if domain(e.ID) == "cover" {
				_, binary := coverButtonTarget(e)
				if (online || demo) && pendingID == "" && coverAvailable(e) && (binary || e.Attributes.Features&coverCanPosition != 0) {
					id = 1000 + page + j
				}
				aw := min(26, max(18, w/5))
				drawCover(dc, rct(x+aw+3, y, w-2*(aw+3), 29), e, id)
				for k, target := range []int{100, 0} {
					ax := x
					if k == 1 {
						ax = x + w - aw
					}
					glyph := "↑"
					if k == 1 {
						glyph = "↓"
					}
					off := swatch(1)
					ink := tileInk(1, fg)
					btn := 0
					action, ok := coverArrowAction(e, target, motionTarget(e.ID))
					if (online || demo) && ok && (pendingID == "" || pendingID == e.ID && action == coverStop && queuedCoverStop == "") {
						btn = 200000 + 2*(page+j) + k
						coverArrows[btn] = arrowTarget{e.ID, target, rct(ax, y, aw, 29)}
					} else {
						off, ink = panel, ash
					}
					if action == coverStop && ok {
						glyph = "■"
						if btn != 0 {
							off = swatch(2)
							ink = tileInk(2, fg)
						}
					}
					rowBtn(dc, ax, y, aw, 29, glyph, btn, off, ink)
				}
			} else {
				button(dc, x, y, w, 29, name, id, col, ink)
				if id != 0 {
					switchTiles[id] = switchTile{e.ID, e.State, rct(x, y, w, 29)}
				}
			}
			if id != 0 {
				boxEntities[id] = e.ID
			}
		}
	}
	fy := height - 28
	up, down := 0, 0
	if page > 0 {
		up = 6
	}
	if page+n < len(es) {
		down = 7
	}
	u, d := "↑", "↓"
	if prefs.Horizontal {
		u, d = "‹", "›"
	}
	rowBtn(dc, 10, fy, 27, 22, u, up, muted, ash)
	rowBtn(dc, width-37, fy, 27, 22, d, down, muted, ash)
	if coverMsg != "" {
		txt(dc, rct(40, fy, width-80, 22), coverMsg, fSmall, amber, true)
	} else if len(es) > 0 {
		label(dc, rct(40, fy, width-80, 22), itoa(page+1)+"–"+itoa(min(page+n, len(es)))+" / "+itoa(len(es)), fSmall, ash, true)
	}
}
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	b := make([]byte, 0, 8)
	for n > 0 {
		b = append([]byte{byte(n%10) + '0'}, b...)
		n /= 10
	}
	return string(b)
}
func invalidate() { call(U, "InvalidateRect", W, 0, 0) }
func edit(x, y, w, h int, s string, password bool) uintptr {
	style := uintptr(0x40000000 | 0x10000000 | 0x00010000 | 0x80)
	if password {
		style |= 0x20
	}
	hWnd := call(U, "CreateWindowExW", 0, wp("EDIT"), wp(s), style, num(sc(x)), num(sc(y)), num(sc(w)), num(sc(h)), W, 0, Inst, 0)
	call(U, "SendMessageW", hWnd, 0x30, fBody, 1)
	call(U, "SendMessageW", hWnd, 0x00C5, 4096, 0)
	return hWnd
}
func val(h uintptr) string {
	b := make([]uint16, 4097)
	call(U, "GetWindowTextW", h, ptr(&b[0]), uintptr(len(b)))
	return strings.TrimSpace(syscall.UTF16ToString(b))
}
func workArea(x, y int) rect {
	r := rect{int32(x), int32(y), int32(x + 1), int32(y + 1)}
	mon := call(U, "MonitorFromRect", ptr(&r), 2)
	m := struct {
		Size          uint32
		Monitor, Work rect
		Flags         uint32
	}{}
	m.Size = uint32(unsafe.Sizeof(m))
	if mon != 0 && call(U, "GetMonitorInfoW", mon, ptr(&m)) != 0 {
		return m.Work
	}
	out := rect{}
	call(U, "SystemParametersInfoW", 48, 0, ptr(&out), 0)
	return out
}
func resize(w, h int) {
	cancelSwitchPress()
	if coverDrag.id != "" {
		finishCoverDrag(0, 0, true)
	}
	clear(switchTiles)
	clear(coverArrows)
	var old rect
	call(U, "GetWindowRect", W, ptr(&old))
	x, y := int(old.L), int(old.T)
	if !setup && prefs.Position {
		x, y = prefs.X, prefs.Y
	}
	work := workArea(x, y)
	if !setup && overlay == "" {
		w, h = fitWidget(w, h, work)
	}
	if !setup && overlay != "" {
		h = min(h, max(150, (int(work.B-work.T)*96/scale)-24))
	}
	x = max(int(work.L), min(x, int(work.R)-sc(w)))
	y = max(int(work.T), min(y, int(work.B)-sc(h)))
	width, height = w, h
	positioning = true
	call(U, "SetWindowPos", W, 0, num(x), num(y), num(sc(w)), num(sc(h)), 0x14)
	rg := call(G, "CreateRoundRectRgn", 0, 0, num(sc(w)+1), num(sc(h)+1), num(sc(27)), num(sc(27)))
	if rg != 0 && call(U, "SetWindowRgn", W, rg, 1) == 0 {
		call(G, "DeleteObject", rg)
	}
	positioning = false
}
func setGlass() {
	call(U, "SetLayeredWindowAttributes", W, 0, glassAlpha(setup, overlay, prefs.Opaque), 2)
}
func wantedWidth() int {
	if prefs.Horizontal {
		return layoutWidth(true, prefs.HorizontalWidth)
	}
	return layoutWidth(false, prefs.VerticalWidth)
}
func wantedSize() (int, int) {
	c := prefs.VerticalWidth
	if prefs.Horizontal {
		c = prefs.HorizontalWidth
	}
	return layoutSize(prefs.Horizontal, c, len(shown()))
}
func fitWidget(w, h int, m rect) (int, int) {
	return min(w, max(124, int(m.R-m.L)*96/scale-16)), min(h, max(102, int(m.B-m.T)*96/scale-24))
}
func resizeWidget() { w, h := wantedSize(); resize(w, h) }
func redrawWidgetSize() {
	if setup || overlay != "" {
		return
	}
	var r rect
	call(U, "GetWindowRect", W, ptr(&r))
	m := workArea(int(r.L), int(r.T))
	w, h := wantedSize()
	w, h = fitWidget(w, h, m)
	if width != w || height != h {
		resize(w, h)
	}
}
func editVisibility(show bool) {
	sw := uintptr(0)
	if show {
		sw = 5
	}
	if Addr != 0 {
		call(U, "ShowWindow", Addr, sw)
	}
	if Token != 0 {
		call(U, "ShowWindow", Token, sw)
	}
}
func showOverlay(o string) {
	overlay = o
	switch o {
	case "menu":
		resize(278, 453)
	case "colors":
		resize(395, 356)
	case "layout":
		resize(295, 278)
	case "devices":
		chooserPage = 0
		resize(360, 146+max(2, min(len(entities), 7))*37)
	case "lang":
		resize(258, 276)
	case "welcome":
		resize(333, 307)
	case "help":
		resize(411, 412)
	case "account":
		resize(373, 299)
	default:
		if setup {
			resize(448, 451)
		} else {
			resizeWidget()
		}
	}
	editVisibility(setup && o == "")
	setGlass()
	invalidate()
}
func changeView(s bool) {
	if !s {
		accountSetup = false
	}
	setup = s
	overlay = ""
	page = 0
	if s {
		resize(448, 451)
		if Addr == 0 {
			Addr = edit(28, 102, 390, 22, prefs.URL, false)
		}
		if prefs.URL == "" && val(Addr) == "" {
			call(U, "SetWindowTextW", Addr, wp("http://homeassistant.local:8123"))
		}
		if Token == 0 {
			Token = edit(28, 243, 390, 22, "", true)
		}
		call(U, "SetFocus", Token)
	} else {
		if Addr != 0 {
			call(U, "DestroyWindow", Addr)
			Addr = 0
		}
		if Token != 0 {
			call(U, "DestroyWindow", Token)
			Token = 0
		}
		resizeWidget()
	}
	setGlass()
	invalidate()
}
func readPin() bool {
	return call(U, "GetWindowLongPtrW", W, num(-20))&0x00000008 != 0
}
func setWindowIcons() {
	if appBigIcon != 0 {
		call(U, "SendMessageW", W, 0x0080, 1, appBigIcon)
	}
	if appSmallIcon != 0 {
		call(U, "SendMessageW", W, 0x0080, 0, appSmallIcon)
	}
}
func setPin(want bool) bool {
	order, flags := pinRequest(want)
	ok := call(U, "SetWindowPos", W, order, 0, 0, 0, 0, flags) != 0
	pinActual = readPin()
	setWindowIcons()
	if !ok || pinActual != want {
		pinNotice = "Windows konnte die Fixierung nicht ändern."
		return false
	}
	pinNotice = ""
	return true
}

var polling, socketOnline, loginSaved bool
var generation, revision, pollTicks int
var cancelLive context.CancelFunc
var sessionContext context.Context

type wireMessage struct {
	gen  int
	data liveUpdate
}

var wire = make(chan wireMessage, 64)

func publish(r result) { res <- r; call(U, "PostMessageW", W, 0x8005, 0, 0) }
func startLive(a API) {
	if cancelLive != nil {
		cancelLive()
	}
	generation++
	socketOnline = false
	polling = false
	pendingID, pendingDesired = "", ""
	clear(motion)
	queuedCoverStop = ""
	coverMsg = ""
	pollTicks = 0
	var ctx context.Context
	ctx, cancelLive = context.WithCancel(context.Background())
	sessionContext = ctx
	g := generation
	go follow(ctx, a, func(u liveUpdate) {
		select {
		case <-ctx.Done():
		case wire <- wireMessage{g, u}:
			call(U, "PostMessageW", W, 0x8006, 0, 0)
		}
	})
}
func consumeWire() {
	var msg wireMessage
	select {
	case msg = <-wire:
	default:
		return
	}
	if msg.gen != generation || demo {
		return
	}
	u := msg.data
	if u.ConnectionChange {
		socketOnline = u.Connected
		if u.Connected {
			online = true
			pollTicks = 0
			poll()
		}
		invalidate()
		return
	}
	revision++
	entities = liveEntity(entities, u)
	reconcileMotions()
	redrawWidgetSize()
	invalidate()
}
func poll() {
	if demo || active.Base == "" || polling {
		return
	}
	polling = true
	a, g, v := active, generation, revision
	go func() {
		items, e := a.list()
		publish(result{Items: items, API: a, Err: e, Mode: "poll", Gen: g, Rev: v})
	}()
}
func login() {
	if demoOnly || busy || !setup || overlay != "" {
		return
	}
	b, e := baseURL(val(Addr))
	if e != nil {
		status = e.Error()
		invalidate()
		return
	}
	t := val(Token)
	if t == "" || strings.ContainsAny(t, " \t\r\n") {
		status = "Bitte einen gültigen Zugriffstoken einfügen."
		invalidate()
		return
	}
	busy = true
	status = ""
	invalidate()
	a := API{b, t}
	go func() { items, e := a.list(); publish(result{Items: items, API: a, Err: e, Mode: "login"}) }()
}
func change(e Entity) {
	if pendingID != "" || active.Base == "" {
		return
	}
	pendingID, pendingDesired = e.ID, wantedSwitchState(e)
	invalidate()
	a, g, ctx := active, generation, sessionContext
	if ctx == nil {
		ctx = context.Background()
	}
	go func() {
		err := a.toggleAndObserve(ctx, e, func(state *Entity) { publish(result{State: state, Mode: "observed", Gen: g}) })
		publish(result{Err: err, Mode: "toggle", Gen: g})
	}()
}
func motionTarget(id string) int {
	if m, ok := motion[id]; ok && time.Now().Before(m.ends) && !m.stopping {
		return m.target
	}
	return -1
}
func reconcileMotions() {
	for id, m := range motion {
		if time.Now().After(m.ends) {
			delete(motion, id)
			continue
		}
		for _, e := range entities {
			if e.ID != id {
				continue
			}
			dir := coverDirection(e)
			if !m.stopping && (coverAtEnd(e, m.target) || m.sawMoving && dir < 0 || dir >= 0 && dir != m.target) {
				delete(motion, id)
			} else if dir == m.target {
				m.sawMoving = true
				motion[id] = m
			}
			break
		}
	}
}
func activateCoverArrow(a arrowTarget) {
	if setup || overlay != "" || !(online || demo) {
		return
	}
	for _, e := range entities {
		if e.ID != a.id {
			continue
		}
		action, ok := coverArrowAction(e, a.target, motionTarget(e.ID))
		if !ok {
			return
		}
		if pendingID != "" {
			if pendingID == e.ID && action == coverStop && queuedCoverStop == "" {
				if m, ok := motion[e.ID]; ok && !m.stopping {
					queuedCoverStop = e.ID
					invalidate()
				}
			}
			return
		}
		if action != coverStop {
			motion[e.ID] = coverMotion{target: action, ends: time.Now().Add(90 * time.Second)}
		} else {
			motion[e.ID] = coverMotion{target: a.target, ends: time.Now().Add(10 * time.Second), stopping: true}
		}
		sendCover(e, action)
		return
	}
}
func setCoverPosition(e Entity, opened int) {
	if pendingID == "" {
		delete(motion, e.ID)
	}
	sendCover(e, opened)
}
func sendCover(e Entity, opened int) {
	if pendingID != "" || !coverAvailable(e) {
		return
	}
	if _, _, err := coverService(e, opened); err != nil {
		return
	}
	if current, ok := coverPosition(e); opened != coverStop && ok && opened == current && coverDirection(e) < 0 {
		return
	}
	coverMsg = ""
	if demo {
		if opened == coverStop {
			delete(motion, e.ID)
			invalidate()
			return
		}
		e.Attributes.Position = &opened
		e.State = "open"
		if opened == 0 {
			e.State = "closed"
		}
		entities = liveEntity(entities, liveUpdate{ID: e.ID, Entity: &e})
		reconcileMotions()
		invalidate()
		return
	}
	if !online || active.Base == "" {
		return
	}
	pendingID = e.ID
	invalidate()
	a, g := active, generation
	go func() {
		state, err := a.setCover(e, opened)
		publish(result{State: state, Err: err, Mode: "cover", Gen: g})
	}()
}

func updateCoverDrag(x int) {
	d := &coverDrag
	if d.id == "" || !d.position {
		return
	}
	if !d.moved && absInt(x-d.start) < max(2, sc(3)) {
		return
	}
	d.moved = true
	opened := coverOpenFromX(x, int(d.tile.L), int(d.tile.R))
	if opened != d.opened {
		d.opened = opened
	}
	invalidate()
}

func finishCoverDrag(x, y int, cancel bool) {
	if !cancel && (!cursorOnTile(W, coverDrag.tile) || !coverDrag.tile.contains(point{int32(x), int32(y)})) {
		cancel = true
	}
	if !cancel {
		updateCoverDrag(x)
	}
	d := coverDrag
	coverDrag = coverDragState{}
	if call(U, "GetCapture") == W {
		call(U, "ReleaseCapture")
	}
	invalidate()
	if cancel || d.id == "" || overlay != "" || setup {
		return
	}
	for _, e := range entities {
		if e.ID != d.id || !coverAvailable(e) {
			continue
		}
		if d.position && d.moved && e.Attributes.Features&coverCanPosition != 0 {
			setCoverPosition(e, d.opened)
		} else if !d.position && absInt(x-d.start) < max(2, sc(3)) && x >= int(d.tile.L) && x < int(d.tile.R) && y >= int(d.tile.T) && y < int(d.tile.B) {
			if opened, ok := coverButtonTarget(e); ok {
				setCoverPosition(e, opened)
			}
		}
		return
	}
}

func saveOrWarn() {
	if !save() {
		status = "Einstellungen konnten nicht gespeichert werden."
	}
}
func consume() {
	var r result
	select {
	case r = <-res:
	default:
		return
	}
	if r.Mode == "login" {
		busy = false
		if r.Err != nil {
			status = r.Err.Error()
			invalidate()
			return
		}
		status = ""
		online = true
		demo = false
		if active.Base != "" && active.Base != r.API.Base {
			prefs.Hidden = nil
			prefs.Order = nil
		}
		active = r.API
		entities = r.Items
		prefs.URL = r.API.Base
		if b, ok := DP([]byte(r.API.Token), true); ok {
			prefs.Secret = base64.StdEncoding.EncodeToString(b)
			loginSaved = save()
			if !loginSaved {
				status = "Login wurde nicht gespeichert."
			}
		} else {
			prefs.Secret = ""
			loginSaved = false
			save()
			status = "Login wurde nicht gespeichert."
		}
		startLive(active)
		changeView(false)
		return
	}
	if r.Gen != generation {
		return
	}
	if r.Mode == "observed" {
		if r.State != nil {
			entities = liveEntity(entities, liveUpdate{ID: r.State.ID, Entity: r.State})
			online = true
			revision++
		}
	} else if r.Mode == "toggle" || r.Mode == "cover" {
		finishedID := pendingID
		pendingID, pendingDesired = "", ""
		if r.Mode == "cover" {
			if m, ok := motion[finishedID]; r.Err != nil || ok && m.stopping {
				delete(motion, finishedID)
			}
			if queuedCoverStop == finishedID {
				queuedCoverStop = ""
				if r.Err == nil {
					for _, e := range entities {
						if e.ID == finishedID && coverAvailable(e) && e.Attributes.Features&coverCanStop != 0 {
							motion[e.ID] = coverMotion{ends: time.Now().Add(10 * time.Second), stopping: true}
							sendCover(e, coverStop)
							return
						}
					}
				}
			}
		}
		if r.Err != nil {
			if r.Mode == "cover" {
				coverMsg = "Rollo: Fehler"
			}
			status = r.Err.Error()
			poll()
			invalidate()
			return
		}
		status = ""
		if r.State != nil {
			entities = liveEntity(entities, liveUpdate{ID: r.State.ID, Entity: r.State})
			revision++
		}
		if r.Mode == "cover" || !socketOnline {
			poll()
		}
	} else if r.Mode == "poll" {
		polling = false
		if r.Err != nil {
			if !socketOnline {
				online = false
				if !setup {
					status = r.Err.Error()
				}
			}
			invalidate()
			return
		}
		online = true
		if !setup && status != "Login wurde nicht gespeichert." {
			status = ""
		}
		entities = mergeSnapshot(entities, r.Items, r.Rev != revision)
	}
	reconcileMotions()
	redrawWidgetSize()
	invalidate()
}
func fake() {
	if cancelLive != nil {
		cancelLive()
	}
	generation++
	active = API{}
	socketOnline = false
	polling = false
	entities = nil
	for i, n := range []string{"Flur LED", "Küche", "Schlafzimmer", "Stehlampe", "Wohnzimmer", "Kinderzimmer", "Büro", "Licht Bad", "Leselampe"} {
		e := Entity{ID: "light.fibonacci_demo_" + strconv.Itoa(i), State: "off"}
		e.Attributes.Name = n
		if n == "Küche" || n == "Wohnzimmer" {
			e.State = "on"
		}
		entities = append(entities, e)
	}
	var covers []Entity
	for i, p := range []int{25, 100, 0} {
		e := Entity{ID: "cover.fibonacci_demo_" + strconv.Itoa(i), State: "open"}
		if p == 0 {
			e.State = "closed"
		}
		e.Attributes.Name = "Rollo " + strconv.Itoa(i+1)
		e.Attributes.DeviceClass = "shutter"
		e.Attributes.Features = coverCanOpen | coverCanClose | coverCanPosition | coverCanStop
		e.Attributes.Position = &p
		covers = append(covers, e)
	}
	entities = append(covers, entities...)
	coverMsg = ""
	demo = true
	online = false
	status = ""
	changeView(false)
}
func hitAction(id int) {
	if overlay == "colors" && id >= 400 && id < 400+len(options) {
		setThemeColor(id - 400)
		return
	}
	if overlay == "devices" {
		if action, ok := reorderButtons[id]; ok {
			if ord, n, changed := moveEntity(entities, prefs.Order, action.id, action.direction); changed {
				saveDeviceOrder(ord, n)
			}
			return
		}
	}
	switch id {
	case 1:
		login()
	case 2:
		if !busy {
			fake()
		}
	case 3:
		if !busy {
			showOverlay("account")
		}
	case 4:
		if setPin(!readPin()) {
			prefs.Pinned = pinActual
			saveOrWarn()
		}
		invalidate()
	case 5:
		if !demo && active.Base != "" {
			poll()
			showOverlay("")
		}
	case 6:
		if overlay == "devices" {
			chooserPage = max(0, chooserPage-1)
		} else if overlay == "" {
			page = max(0, page-1)
		}
		invalidate()
	case 7:
		if overlay == "devices" {
			chooserPage = min(max(0, len(entities)-chooserSize()), chooserPage+1)
		} else if overlay == "" {
			page = min(max(0, len(shown())-pageSize()), page+1)
		}
		invalidate()
	case 8:
		call(U, "DestroyWindow", W)
	case 9, 19:
		prefs.Opaque = id == 19
		setGlass()
		saveOrWarn()
		invalidate()
	case 10:
		showOverlay("menu")
	case 11:
		if overlay == "welcome" {
			call(U, "DestroyWindow", W)
			return
		}
		if setup || overlay == "menu" {
			showOverlay("")
		} else {
			showOverlay("menu")
		}
	case 12:
		showOverlay("devices")
	case 13:
		showOverlay("lang")
	case 14:
		showOverlay("help")
	case 15:
		if !demoOnly && !busy {
			status = ""
			accountSetup = true
			changeView(true)
		}
	case 16:
		for _, e := range entities {
			delete(prefs.Hidden, e.ID)
		}
		page = 0
		saveOrWarn()
		invalidate()
	case 17:
		if prefs.Hidden == nil {
			prefs.Hidden = map[string]bool{}
		}
		for _, e := range entities {
			prefs.Hidden[e.ID] = true
		}
		page = 0
		saveOrWarn()
		invalidate()
	case 21:
		showOverlay("layout")
	case 27:
		showOverlay("colors")
	case 28:
		if overlay == "colors" {
			prefs.Colors = nil
			refreshTheme()
		}
	case 22, 23:
		prefs.Horizontal = id == 23
		page = 0
		saveOrWarn()
		invalidate()
	case 24, 25:
		delta := 18
		if prefs.Horizontal {
			delta = 44
		}
		if id == 24 {
			delta = -delta
		}
		n := layoutWidth(prefs.Horizontal, wantedWidth()+delta)
		if prefs.Horizontal {
			prefs.HorizontalWidth = n
		} else {
			prefs.VerticalWidth = n
		}
		page = 0
		saveOrWarn()
		invalidate()
	case 26:
		prefs.Horizontal = false
		prefs.HorizontalWidth = 0
		prefs.VerticalWidth = 0
		page = 0
		saveOrWarn()
		invalidate()
	case 20:
		prefs.Order = visibleFirst(entities, prefs.Order, prefs.Hidden)
		chooserPage = 0
		page = 0
		saveOrWarn()
		invalidate()
	case 18:
		if !busy {
			changeView(false)
			showOverlay("account")
		}
	default:
		if id >= 30 && id < 30+len(locales) {
			prefs.Lang = locales[id-30].code
			saveOrWarn()
			if setup || overlay == "welcome" {
				showOverlay("")
			} else {
				showOverlay("menu")
			}
			return
		}
		if entityID, ok := boxEntities[id]; ok && id >= 100000 && overlay == "devices" {
			toggleVisible(entityID)
			return
		}

	}
}

type deviceDrag struct {
	source, target       string
	startX, startY, x, y int
	grabOffset           int
	active               bool
}

var drag deviceDrag

var blendDLL = syscall.NewLazyDLL("msimg32.dll")

func drawDragGhost(dc uintptr, es []Entity) {
	if !drag.active {
		return
	}
	name := ""
	for _, e := range es {
		if e.ID == drag.source {
			name = e.Name()
			break
		}
	}
	if name == "" {
		return
	}
	y := max(sc(deviceRowTop), min(sc(deviceRowTop+chooserSize()*deviceRowStep-32), drag.y-drag.grabOffset))
	w, h := sc(width-32), sc(32)
	dx := max(-sc(9), min(sc(9), (drag.x-drag.startX)/4))
	x := sc(16) + dx
	if w < 1 || h < 1 {
		return
	}
	mem := call(G, "CreateCompatibleDC", dc)
	if mem == 0 {
		return
	}
	defer call(G, "DeleteDC", mem)
	bmp := call(G, "CreateCompatibleBitmap", dc, num(w), num(h))
	if bmp == 0 {
		return
	}
	defer call(G, "DeleteObject", bmp)
	old := call(G, "SelectObject", mem, bmp)
	defer call(G, "SelectObject", mem, old)
	solid(mem, rect{0, 0, int32(w), int32(h)}, accent)
	label(mem, rect{int32(sc(9)), 0, int32(w - sc(38)), int32(h)}, name, fBold, uintptr(readableInk(uint32(accent))), false)
	label(mem, rect{int32(w - sc(36)), 0, int32(w - sc(8)), int32(h)}, "⠿", fBold, uintptr(readableInk(uint32(accent))), true)
	// AC_SRC_OVER, constant opacity, no per-pixel alpha.
	call(blendDLL, "AlphaBlend", dc, num(x), num(y), num(w), num(h), mem, 0, 0, num(w), num(h), 0xaa0000)
}
func dragDown(es []Entity, src, dst string) bool {
	for _, e := range es {
		if e.ID == src {
			return true
		}
		if e.ID == dst {
			return false
		}
	}
	return false
}
func toggleVisible(id string) {
	if prefs.Hidden == nil {
		prefs.Hidden = map[string]bool{}
	}
	if prefs.Hidden[id] {
		delete(prefs.Hidden, id)
	} else {
		prefs.Hidden[id] = true
	}
	page = 0
	saveOrWarn()
	invalidate()
}
func dragLocation(x, y int) string {
	es := orderedEntities(entities, prefs.Order)
	count := min(chooserSize(), len(es)-chooserPage)
	if count < 1 || x < -sc(24) || x > sc(width+24) {
		return ""
	}
	row := max(0, min(count-1, (y-sc(deviceRowTop))/sc(deviceRowStep)))
	return es[chooserPage+row].ID
}
func dragMove(x, y int) {
	if drag.source == "" {
		return
	}
	drag.x, drag.y = x, y
	if !drag.active && max(absInt(x-drag.startX), absInt(y-drag.startY)) >= sc(5) {
		drag.active = true
		call(U, "SetTimer", W, 2, 130, 0)
	}
	if drag.active {
		next := dragLocation(x, y)
		if drag.target != next {
			drag.target = next
			invalidate()
		}
	}
}
func absInt(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
func dragScroll() {
	if !drag.active || drag.x < -sc(24) || drag.x > sc(width+24) {
		return
	}
	orig := chooserPage
	if drag.y < sc(deviceRowTop+9) {
		chooserPage = max(0, chooserPage-1)
	}
	if drag.y >= sc(deviceRowTop+chooserSize()*deviceRowStep-13) {
		chooserPage = min(max(0, len(entities)-chooserSize()), chooserPage+1)
	}
	if chooserPage != orig {
		drag.target = dragLocation(drag.x, drag.y)
		invalidate()
	}
}
func saveDeviceOrder(ord []string, n int) {
	prefs.Order = ord
	if n < chooserPage {
		chooserPage = n
	} else if n >= chooserPage+chooserSize() {
		chooserPage = n - chooserSize() + 1
	}
	page = 0
	saveOrWarn()
	invalidate()
}
func finishDrag(x, y int, cancel bool) {
	if drag.source == "" {
		return
	}
	dragMove(x, y)
	d := drag
	drag = deviceDrag{}
	call(U, "KillTimer", W, 2)
	if call(U, "GetCapture") == W {
		call(U, "ReleaseCapture")
	}
	if !cancel && overlay == "devices" {
		if d.active && d.target != "" {
			if ord, n, ok := placeEntity(entities, prefs.Order, d.source, d.target); ok {
				saveDeviceOrder(ord, n)
			}
		} else if !d.active && dragLocation(x, y) == d.source {
			toggleVisible(d.source)
		}
	}
	invalidate()
}

var editBrush uintptr

// Verify current screen position as well as the queued mouse event. A
// captured mouse-up can belong to another window or a point off the tile.
func cursorOnTile(h uintptr, bounds rect) bool {
	var at point
	if call(U, "GetCursorPos", ptr(&at)) == 0 {
		return false
	}
	packed := uintptr(uint32(at.X)) | uintptr(uint64(uint32(at.Y))<<32)
	return call(U, "WindowFromPoint", packed) == h &&
		call(U, "ScreenToClient", h, ptr(&at)) != 0 && bounds.contains(at)
}

func cancelArrow() {
	if heldArrow.target.id == "" {
		return
	}
	heldArrow = arrowPress{}
	if call(U, "GetCapture") == W {
		call(U, "ReleaseCapture")
	}
}
func cancelSwitchPress() {
	if switchDown.tile.id == "" {
		return
	}
	switchDown = switchPress{}
	if W != 0 && call(U, "GetCapture") == W {
		call(U, "ReleaseCapture")
	}
}

func releaseSwitch(h uintptr, at point) {
	var painted switchTile
	for _, tile := range switchTiles {
		if tile.bounds.contains(at) {
			painted = tile
			break
		}
	}
	ready := !setup && overlay == "" && pendingID == "" && (demo || online) &&
		call(U, "GetCapture") == h && cursorOnTile(h, painted.bounds)
	for i, e := range entities {
		if e.ID != switchDown.tile.id {
			continue
		}
		if switchDown.release(painted, e, at, int32(sc(5)), ready) {
			if demo {
				if e.State == "on" {
					entities[i].State = "off"
				} else {
					entities[i].State = "on"
				}
				invalidate()
			} else {
				change(e)
			}
		}
		break
	}
	switchDown = switchPress{}
	if call(U, "GetCapture") == h {
		call(U, "ReleaseCapture")
	}
}

func wnd(h uintptr, m uint32, w, l uintptr) uintptr {
	switch m {
	case 0x000F:
		var ps paint
		dc := call(U, "BeginPaint", h, ptr(&ps))
		if dc != 0 && width > 0 {
			mem := call(G, "CreateCompatibleDC", dc)
			bmp := call(G, "CreateCompatibleBitmap", dc, num(sc(width)), num(sc(height)))
			if mem != 0 && bmp != 0 {
				old := call(G, "SelectObject", mem, bmp)
				draw(mem)
				call(G, "BitBlt", dc, 0, 0, num(sc(width)), num(sc(height)), mem, 0, 0, 0x00CC0020)
				call(G, "SelectObject", mem, old)
			} else {
				draw(dc)
			}
			if bmp != 0 {
				call(G, "DeleteObject", bmp)
			}
			if mem != 0 {
				call(G, "DeleteDC", mem)
			}
		}
		call(U, "EndPaint", h, ptr(&ps))
		return 0
	case 0x0014:
		return 1
	case 0x0133:
		call(G, "SetTextColor", w, fg)
		call(G, "SetBkColor", w, panel)
		return editBrush
	case 0x0201:
		cancelSwitchPress()
		cancelArrow()
		x, y := int32(int16(l)), int32(int16(l>>16))
		for _, b := range boxes {
			r := b.R
			if x >= r.L && x < r.R && y >= r.T && y < r.B {
				if overlay == "devices" && b.ID >= 100000 {
					if id, ok := boxEntities[b.ID]; ok {
						drag = deviceDrag{source: id, startX: int(x), startY: int(y), x: int(x), y: int(y), grabOffset: int(y - r.T)}
						call(U, "SetCapture", h)
						return 0
					}
				}
				if a, ok := coverArrows[b.ID]; ok {
					if cursorOnTile(h, r) {
						heldArrow = arrowPress{a, point{x, y}}
						call(U, "SetCapture", h)
						if call(U, "GetCapture") != h {
							heldArrow = arrowPress{}
						}
					}
					return 0
				}
				if tile, ok := switchTiles[b.ID]; ok {
					if !setup && overlay == "" && pendingID == "" && (demo || online) && cursorOnTile(h, r) {
						switchDown = switchPress{tile: tile, start: point{x, y}}
						call(U, "SetCapture", h)
						if call(U, "GetCapture") != h {
							switchDown = switchPress{}
						}
					}
					return 0
				}
				if overlay == "" && !setup && pendingID == "" && (demo || online) {
					id := boxEntities[b.ID]
					if domain(id) == "cover" && cursorOnTile(h, r) {
						for _, e := range entities {
							if e.ID == id && coverAvailable(e) {
								_, binary := coverButtonTarget(e)
								position := e.Attributes.Features&coverCanPosition != 0
								if position || binary {
									coverMsg = ""
									coverDrag = coverDragState{id: id, tile: r, start: int(x), position: position}
									call(U, "SetCapture", h)
								}
								break
							}
						}
						return 0
					}
				}
				hitAction(b.ID)
				return 0
			}
		}
		if y < int32(sc(44)) {
			call(U, "ReleaseCapture")
			var cursor point
			call(U, "GetCursorPos", ptr(&cursor))
			packed := uintptr(uint16(cursor.X)) | (uintptr(uint16(cursor.Y)) << 16)
			call(U, "SendMessageW", h, 0x00a1, 2, packed)
		}
		return 0
	case 0x0200:
		if heldArrow.target.id != "" {
			if w&1 == 0 || !heldArrow.target.bounds.contains(point{int32(int16(l)), int32(int16(l >> 16))}) {
				cancelArrow()
			}
			return 0
		}
		if switchDown.tile.id != "" {
			if w&1 == 0 || !switchDown.staysInside(point{int32(int16(l)), int32(int16(l >> 16))}, int32(sc(5))) {
				cancelSwitchPress()
			}
			return 0
		}
		if coverDrag.id != "" {
			updateCoverDrag(int(int16(l)))
			return 0
		}
		if drag.source != "" {
			dragMove(int(int16(l)), int(int16(l>>16)))
			return 0
		}
	case 0x0202:
		if heldArrow.target.id != "" {
			press := heldArrow
			at := point{int32(int16(l)), int32(int16(l >> 16))}
			ready := call(U, "GetCapture") == h && press.target.bounds.contains(at) && cursorOnTile(h, press.target.bounds) &&
				absInt(int(at.X-press.start.X)) <= sc(5) && absInt(int(at.Y-press.start.Y)) <= sc(5)
			cancelArrow()
			if ready {
				for _, a := range coverArrows {
					if a == press.target {
						activateCoverArrow(a)
						break
					}
				}
			}
			return 0
		}
		if switchDown.tile.id != "" {
			releaseSwitch(h, point{int32(int16(l)), int32(int16(l >> 16))})
			return 0
		}
		if coverDrag.id != "" {
			finishCoverDrag(int(int16(l)), int(int16(l>>16)), false)
			return 0
		}
		if drag.source != "" {
			finishDrag(int(int16(l)), int(int16(l>>16)), false)
			return 0
		}
	case 0x001F, 0x0215:
		cancelSwitchPress()
		cancelArrow()
		if coverDrag.id != "" {
			finishCoverDrag(0, 0, true)
			return 0
		}
		if drag.source != "" {
			finishDrag(drag.x, drag.y, true)
			return 0
		}
	case 0x0006:
		if uint16(w) == 0 {
			cancelSwitchPress()
			cancelArrow()
		}
	case 0x0100:
		if w == 0x1B && coverDrag.id != "" {
			finishCoverDrag(0, 0, true)
			return 0
		}
	case 0x020A:
		cancelSwitchPress()
		cancelArrow()
		clear(switchTiles)
		clear(coverArrows)
		if coverDrag.id != "" {
			return 0
		}
		if !setup {
			if int16(w>>16) > 0 {
				hitAction(6)
			} else {
				hitAction(7)
			}
		}
		return 0
	case 0x02A3:
		return 0
	case 0x0232:
		if !positioning && !setup {
			var r rect
			call(U, "GetWindowRect", h, ptr(&r))
			prefs.X, prefs.Y = int(r.L), int(r.T)
			prefs.Position = true
			save()
		}
		return 0
	case 0x0113:
		if w == 2 {
			dragScroll()
			return 0
		}
		// Drain queued results even if Windows did not deliver the original custom wake message.
		for n := 0; n < 16 && len(res) > 0; n++ {
			consume()
		}
		for n := 0; n < 32 && len(wire) > 0; n++ {
			consumeWire()
		}
		pollTicks++
		if !socketOnline || len(motion) > 0 || pollTicks%4 == 0 {
			poll()
		}
		return 0
	case 0x8005:
		consume()
		return 0
	case 0x8006:
		consumeWire()
		return 0
	case 0x0010:
		cancelSwitchPress()
		call(U, "DestroyWindow", h)
		return 0
	case 0x0002:
		call(U, "PostQuitMessage", 0)
		return 0
	}
	return call(U, "DefWindowProcW", h, uintptr(m), w, l)
}
func main() {
	runtime.LockOSThread()
	call(U, "SetProcessDPIAware")
	if p := U.NewProc("GetDpiForSystem"); p.Find() == nil {
		if n, _, _ := p.Call(); n >= 96 && n <= 240 {
			scale = int(n)
		}
	}
	for _, arg := range os.Args[1:] {
		if arg == "--demo" {
			demoOnly = true
		}
	}
	if demoOnly {
		prefs = config{Lang: "de"}
	} else {
		load()
	}
	applyTheme()
	Inst = call(K, "GetModuleHandleW", 0)
	fBig, fBody, fSmall, fBold = font(23, 650), font(15, 400), font(12, 450), font(14, 650)
	editBrush = brush(panel)
	class := wide("HomeAssistantLeisteNative")
	// Numeric ID 1 is the RT_GROUP_ICON generated from the Fibonacci SVG/ICO.
	brandIcon = call(U, "LoadImageW", Inst, 1, 1, num(sc(48)), num(sc(48)), 0x8000)
	appBigIcon = call(U, "LoadIconW", Inst, 1)
	appSmallIcon = call(U, "LoadImageW", Inst, 1, 1, num(sc(16)), num(sc(16)), 0x8000)
	c := wc{Proc: syscall.NewCallback(wnd), Instance: Inst, Cursor: call(U, "LoadCursorW", 0, 32512), Name: class, Icon: appBigIcon, Small: appSmallIcon}
	c.Size = uint32(unsafe.Sizeof(c))
	if call(U, "RegisterClassExW", ptr(&c)) == 0 {
		return
	}
	var work rect
	call(U, "SystemParametersInfoW", 48, 0, ptr(&work), 0)
	x, y := max(int(work.L)+sc(20), int(work.R)-sc(470)), int(work.T)+sc(40)
	if prefs.Position && prefs.X >= int(work.L) && prefs.X < int(work.R)-sc(100) && prefs.Y >= int(work.T) && prefs.Y < int(work.B)-sc(35) {
		x, y = prefs.X, prefs.Y
	}
	if b, e := baseURL(prefs.URL); e == nil && prefs.Secret != "" {
		if raw, e := base64.StdEncoding.DecodeString(prefs.Secret); e == nil {
			if token, ok := DP(raw, false); ok {
				active = API{b, string(token)}
				loginSaved = true
			}
		}
	}
	setup = active.Base == ""
	width, height = wantedSize()
	if setup {
		width, height = 448, 451
	}
	W = call(U, "CreateWindowExW", 0x000c0000, ptr(class), wp("Home Assistant Quick Bar"), 0x82000000, num(x), num(y), num(sc(width)), num(sc(height)), 0, 0, Inst, 0)
	if W == 0 {
		return
	}
	setWindowIcons()
	if demoOnly {
		fake()
	} else {
		changeView(setup)
	}
	if !hasLanguage(prefs.Lang) {
		showOverlay("welcome")
	}
	call(U, "ShowWindow", W, 5)
	setPin(prefs.Pinned)
	call(U, "UpdateWindow", W)
	if !setup && !demo {
		startLive(active)
		poll()
	}
	call(U, "SetTimer", W, 1, 2000, 0)
	var m message
	for {
		a := int32(call(U, "GetMessageW", ptr(&m), 0, 0, 0))
		if a <= 0 {
			break
		}
		if m.Message == 0x100 {
			if m.W == 27 {
				if heldArrow.target.id != "" {
					cancelArrow()
					continue
				}
				if switchDown.tile.id != "" {
					cancelSwitchPress()
					continue
				}
				if coverDrag.id != "" {
					finishCoverDrag(0, 0, true)
					continue
				}
				if drag.source != "" {
					finishDrag(drag.x, drag.y, true)
					continue
				}
				if overlay != "" {
					hitAction(11)
				} else if setup && accountSetup {
					hitAction(18)
				} else {
					call(U, "DestroyWindow", W)
				}
				continue
			}
			if setup && overlay == "" && m.W == 13 {
				login()
				continue
			}
			if setup && overlay == "" && m.W == 9 {
				if call(U, "GetFocus") == Addr {
					call(U, "SetFocus", Token)
				} else {
					call(U, "SetFocus", Addr)
				}
				continue
			}
			if !setup && (m.W == 0x25 || m.W == 0x26) {
				hitAction(6)
				continue
			}
			if !setup && (m.W == 0x27 || m.W == 0x28) {
				hitAction(7)
				continue
			}
		}
		call(U, "TranslateMessage", ptr(&m))
		call(U, "DispatchMessageW", ptr(&m))
	}
}
