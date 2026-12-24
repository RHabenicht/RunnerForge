//go:build windows

package main

import (
	"fmt"
	"nsrcgii/srcapp"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

var quoteWindow, quoteOwner uintptr
var quoteRegistered bool
var quoteFields map[int]uintptr
var quoteOptions srcapp.DeckConstruction

func openQuoteEditor(owner uintptr) {
	if quoteWindow != 0 {
		return
	}
	options, err := srcapp.ParseDeckConstruction(get(contentsFields[17]))
	if err != nil {
		procMessage.Call(owner, uintptr(unsafe.Pointer(ptr(err.Error()))), uintptr(unsafe.Pointer(ptr("Construction options"))), MB_ICONWARNING)
		return
	}
	quoteOptions = srcapp.DeckConstruction{ASIST: "hot"}
	if options != nil {
		quoteOptions = *options
	}
	inst, _, _ := procModule.Call(0)
	class := ptr("RunnerForgeQuoteEditor")
	if !quoteRegistered {
		wc := wndclassex{WndProc: syscall.NewCallback(quoteProc), Instance: inst, Background: uiBackground, ClassName: class}
		wc.CbSize = uint32(unsafe.Sizeof(wc))
		if ok, _, _ := procReg.Call(uintptr(unsafe.Pointer(&wc))); ok == 0 {
			return
		}
		quoteRegistered = true
	}
	bounds := editorWindowBounds(owner, 750, 570)
	quoteOwner = owner
	quoteWindow, _, _ = procCreate.Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(ptr("Cyberdeck construction options — RunnerForge"))), (WS_OVERLAPPEDWINDOW&^0x00020000)|WS_VISIBLE|windowScrollStyles|0x02000000, uintptr(bounds.x), uintptr(bounds.y), uintptr(bounds.w), uintptr(bounds.h), owner, 0, inst, 0)
	if quoteWindow != 0 {
		user32.NewProc("EnableWindow").Call(owner, 0)
	}
}
func quoteControl(hwnd uintptr, class, label string, style uint32, x, y, w, h, id int) uintptr {
	ex, style := modernControlStyle(class, style)
	v, _, _ := procCreate.Call(ex, uintptr(unsafe.Pointer(ptr(class))), uintptr(unsafe.Pointer(ptr(label))), uintptr(style|WS_CHILD|WS_VISIBLE), uintptr(x), uintptr(y), uintptr(w), uintptr(h), hwnd, uintptr(id), 0, 0)
	setUIFont(v, 0)
	styleInput(v, class)
	rememberFixedControl(hwnd, v, uiRect{x, y, w, h})
	if id != 0 {
		quoteFields[id] = v
	}
	return v
}
func quoteChoice(id int, values []string) string {
	n := send(quoteFields[id], CB_GETCURSEL, 0, 0)
	if n < uintptr(len(values)) {
		return values[n]
	}
	return ""
}
func quoteNumber(id int, label string) (int, error) {
	v, e := strconv.Atoi(strings.TrimSpace(get(quoteFields[id])))
	if e != nil || v < 0 {
		return 0, fmt.Errorf("%s must be a nonnegative whole number", label)
	}
	return v, nil
}
func quoteChecked(id int) bool { return send(quoteFields[id], 0x00f0, 0, 0) == 1 }

var quoteASIST = []string{"hot", "cold"}
var quoteWireless = []string{"none", "cellular", "radio", "laser", "microwave", "satellite"}

func quoteRead() (*srcapp.DeckConstruction, error) {
	o := &srcapp.DeckConstruction{ASIST: quoteChoice(1, quoteASIST), ICCM: quoteChecked(2), RealityFilter: quoteChecked(3), RASOverride: quoteChecked(4), Maser: quoteChecked(10), Wireless: quoteChoice(8, quoteWireless), Hardwired: strings.TrimSpace(get(quoteFields[13]))}
	if o.Wireless == "none" {
		o.Wireless = ""
	}
	for _, f := range []struct {
		id     int
		label  string
		target *int
	}{{5, "Cable cost", &o.CableCost}, {6, "Extra ports", &o.ExtraPorts}, {7, "Discount", &o.Discount}, {9, "Wireless rating", &o.WirelessRating}, {11, "Wireless device cost", &o.WirelessDeviceCost}, {12, "Accessory cost", &o.MiscCost}} {
		n, e := quoteNumber(f.id, f.label)
		if e != nil {
			return nil, e
		}
		*f.target = n
	}
	if o.Discount > 25 {
		return nil, fmt.Errorf("Discount must be between 0 and 25 percent")
	}
	if strings.Contains(o.Hardwired, "/") {
		return nil, fmt.Errorf("Use comma-separated hardwired component names")
	}
	return srcapp.ParseDeckConstruction(o.String())
}
func quoteProc(hwnd uintptr, ev uint32, wp, lp uintptr) uintptr {
	if viewportMessage(hwnd, ev, wp, lp) {
		return 0
	}
	switch ev {
	case WM_CREATE:
		quoteFields = map[int]uintptr{}
		o := quoteOptions
		label := func(s string, x, y, w int) { quoteControl(hwnd, "STATIC", s, 0, x, y, w, 20, 0) }
		number := func(s string, n, x, y, w, id int) {
			label(s, x, y, w)
			quoteControl(hwnd, "EDIT", strconv.Itoa(n), WS_TABSTOP|ES_AUTOHSCROLL, x, y+23, w, 26, id)
		}
		choice := func(values []string, selected string, x, y, w, id int) {
			c := quoteControl(hwnd, "COMBOBOX", "", CBS_DROPDOWNLIST|WS_TABSTOP|WS_VSCROLL, x, y, w, 180, id)
			for i, v := range values {
				send(c, CB_ADDSTRING, 0, uintptr(unsafe.Pointer(ptr(v))))
				if v == selected {
					send(c, CB_SETCURSEL, uintptr(i), 0)
				}
			}
		}
		check := func(s string, v bool, x, y, w, id int) {
			c := quoteControl(hwnd, "BUTTON", s, WS_TABSTOP|3, x, y, w, 26, id)
			if v {
				send(c, 0x00f1, 1, 0)
			}
		}
		title := quoteControl(hwnd, "STATIC", "Commissioned external cyberdeck", 0, 22, 15, 660, 29, 0)
		setUIFont(title, 1)
		label("ASIST interface", 22, 58, 160)
		choice(quoteASIST, o.ASIST, 22, 80, 180, 1)
		check("ICCM filter", o.ICCM, 226, 78, 145, 2)
		check("Reality filter", o.RealityFilter, 385, 78, 145, 3)
		check("RAS override", o.RASOverride, 540, 78, 145, 4)
		number("Cable cost (¥)", o.CableCost, 22, 122, 205, 5)
		number("Extra FUP ports", o.ExtraPorts, 250, 122, 205, 6)
		number("Discount (0–25%)", o.Discount, 478, 122, 205, 7)
		h := quoteControl(hwnd, "STATIC", "Connections & accessories", 0, 22, 186, 660, 26, 0)
		setUIFont(h, 1)
		label("Wireless interface", 22, 224, 205)
		w := o.Wireless
		if w == "" {
			w = "none"
		}
		choice(quoteWireless, w, 22, 247, 205, 8)
		number("Wireless rating (0 if fixed)", o.WirelessRating, 250, 224, 205, 9)
		number("Device cost (¥)", o.WirelessDeviceCost, 478, 224, 205, 11)
		check("Maser connection", o.Maser, 22, 298, 205, 10)
		number("Other accessory base cost (¥)", o.MiscCost, 250, 288, 433, 12)
		label("Hardwired components (comma-separated keys, all, or blank)", 22, 352, 661)
		quoteControl(hwnd, "EDIT", o.Hardwired, WS_TABSTOP|ES_AUTOHSCROLL, 22, 375, 661, 28, 13)
		label("Options are applied to the loadout only when you confirm the record editor.", 22, 414, 661)
		for i, s := range []string{"Use options", "Clear quote", "Cancel"} {
			quoteControl(hwnd, "BUTTON", s, WS_TABSTOP, 22+i*225, 456, 211, 34, 100+i)
		}
		layoutFixedEditor(hwnd, quoteMinWidth, quoteMinHeight)
		return 0
	case 0x0024:
		applyResizeLimits(hwnd, lp)
		return 0
	case 0x0005:
		if wp != 1 && len(quoteFields) > 0 && windowViewports[hwnd] != nil {
			layoutFixedEditor(hwnd, quoteMinWidth, quoteMinHeight)
		}
		return 0
	case 0x002b:
		if drawModernButton(hwnd, lp) {
			return 1
		}
	case 0x0133, 0x0134:
		return styleEditColor(wp)
	case 0x0138:
		return styleStatic(wp, lp, false)
	case WM_COMMAND:
		switch int(wp & 0xffff) {
		case 100:
			o, e := quoteRead()
			if e != nil {
				procMessage.Call(hwnd, uintptr(unsafe.Pointer(ptr(e.Error()))), uintptr(unsafe.Pointer(ptr("Construction options"))), MB_ICONWARNING)
				return 0
			}
			set(contentsFields[17], o.String())
			contentsDirty = true
			procDestroy.Call(hwnd)
		case 101:
			set(contentsFields[17], "")
			contentsDirty = true
			procDestroy.Call(hwnd)
		case 102:
			procDestroy.Call(hwnd)
		}
		return 0
	case WM_CLOSE:
		procDestroy.Call(hwnd)
		return 0
	case WM_DESTROY:
		delete(windowViewports, hwnd)
		quoteWindow = 0
		if quoteOwner != 0 {
			user32.NewProc("EnableWindow").Call(quoteOwner, 1)
			user32.NewProc("SetForegroundWindow").Call(quoteOwner)
		}
		quoteOwner = 0
		return 0
	}
	r, _, _ := procDef.Call(hwnd, uintptr(ev), wp, lp)
	return r
}
