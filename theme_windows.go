package main

import (
	"runtime"
	"syscall"
	"unsafe"
)

var commonDialogs = syscall.NewLazyDLL("comdlg32.dll")
var pickerSlots = [16]uint32{}

type chooseColor struct {
	size                 uint32
	owner, instance      uintptr
	result               uint32
	custom               *uint32
	flags                uint32
	data, hook, template uintptr
}

func swatch(i int) uintptr { return uintptr(themeColor(prefs.Colors, options[i])) }
func tileInk(i int, fallback uintptr) uintptr {
	if v, ok := customColor(prefs.Colors, "tileText"); ok {
		return uintptr(v)
	}
	if _, ok := customColor(prefs.Colors, options[i].key); ok {
		return uintptr(readableInk(uint32(swatch(i))))
	}
	return fallback
}
func applyTheme() {
	bg = uintptr(darkenRef(uint32(swatch(4)), 9))
	panel, muted, fg, ash, accent, mint, amber = swatch(5), swatch(6), swatch(7), swatch(8), swatch(9), swatch(10), swatch(11)
}
func refreshTheme() {
	applyTheme()
	old := editBrush
	editBrush = brush(panel)
	if old != 0 {
		call(G, "DeleteObject", old)
	}
	saveOrWarn()
	invalidate()
}

var pickingColor bool

func setThemeColor(i int) {
	if pickingColor {
		return
	}
	pickingColor = true
	defer func() { pickingColor = false }()
	cc := chooseColor{owner: W, result: uint32(swatch(i)), custom: &pickerSlots[0], flags: 0x1 | 0x2 | 0x100}
	cc.size = uint32(unsafe.Sizeof(cc))
	ok, _, _ := commonDialogs.NewProc("ChooseColorW").Call(uintptr(unsafe.Pointer(&cc)))
	runtime.KeepAlive(&cc)
	if ok != 0 {
		if prefs.Colors == nil {
			prefs.Colors = map[string]uint32{}
		}
		prefs.Colors[options[i].key] = cc.result & 0xffffff
		refreshTheme()
	}
}
