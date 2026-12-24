//go:build windows

package main

import (
	"strings"
	"unsafe"
)

// All colors are COLORREFs (BGR), not web RGB integers.
func rgb(r, g, b uint32) uintptr { return uintptr(r | g<<8 | b<<16) }

var (
	canvasColor      = rgb(238, 242, 246)
	surfaceColor     = rgb(255, 255, 255)
	inkColor         = rgb(24, 39, 56)
	mutedColor       = rgb(76, 91, 108)
	outlineColor     = rgb(202, 212, 223)
	headerColor      = rgb(22, 36, 52)
	headerText       = rgb(235, 242, 249)
	headerSecondary  = rgb(183, 203, 220)
	accentColor      = rgb(0, 113, 128)
	accentPressed    = rgb(0, 82, 96)
	uiHeaderBrush    uintptr
	highContrast     bool
	drawThemeEnabled bool
)

type highContrastInfo struct {
	Size, Flags uint32
	Scheme      uintptr
}

func configureContrast() {
	hc := highContrastInfo{Size: uint32(unsafe.Sizeof(highContrastInfo{}))}
	ok, _, _ := user32.NewProc("SystemParametersInfoW").Call(0x0042, uintptr(hc.Size), uintptr(unsafe.Pointer(&hc)), 0)
	highContrast = ok != 0 && hc.Flags&1 != 0
	drawThemeEnabled = !highContrast
	if highContrast {
		sys := user32.NewProc("GetSysColor")
		c := func(n uintptr) uintptr { v, _, _ := sys.Call(n); return v }
		canvasColor, surfaceColor, inkColor = c(15), c(5), c(8)
		mutedColor, outlineColor, headerColor = inkColor, c(16), canvasColor
		headerText, headerSecondary = inkColor, inkColor
	}
}
func modernControlStyle(class string, style uint32) (uintptr, uint32) {
	if class == "EDIT" || class == "LISTBOX" {
		// A flat single border instead of the old recessed CLIENTEDGE.
		return 0, style | WS_BORDER
	}
	if drawThemeEnabled && class == "BUTTON" && style&0xf == BS_PUSHBUTTON {
		return 0, style | 0x0000000b // BS_OWNERDRAW, native keyboard and click behavior
	}
	return 0, style
}
func styleInput(hwnd uintptr, class string) {
	if hwnd == 0 {
		return
	}
	if class == "EDIT" {
		send(hwnd, 0x00d3, 3, uintptr(7|7<<16)) // EM_SETMARGINS (single-line)
	}
	if class == "COMBOBOX" {
		send(hwnd, 0x0153, ^uintptr(0), 24) // CB_SETITEMHEIGHT, selection field
	}
}
func setColors(dc, fg, bg uintptr) {
	gdi32.NewProc("SetTextColor").Call(dc, fg)
	gdi32.NewProc("SetBkColor").Call(dc, bg)
}
func solid(color uintptr) uintptr { b, _, _ := gdi32.NewProc("CreateSolidBrush").Call(color); return b }
func fill(dc uintptr, r rectangle, brush uintptr) {
	user32.NewProc("FillRect").Call(dc, uintptr(unsafe.Pointer(&r)), brush)
}
func rounded(dc uintptr, r rectangle, bg, edge uintptr, radius int) {
	if r.Right <= r.Left || r.Bottom <= r.Top {
		return
	}
	b := solid(bg)
	p, _, _ := gdi32.NewProc("CreatePen").Call(0, 1, edge)
	if b == 0 || p == 0 {
		if b != 0 {
			gdi32.NewProc("DeleteObject").Call(b)
		}
		if p != 0 {
			gdi32.NewProc("DeleteObject").Call(p)
		}
		return
	}
	selectObject := gdi32.NewProc("SelectObject")
	oldB, _, _ := selectObject.Call(dc, b)
	oldP, _, _ := selectObject.Call(dc, p)
	gdi32.NewProc("RoundRect").Call(dc, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right), uintptr(r.Bottom), uintptr(radius), uintptr(radius))
	selectObject.Call(dc, oldP)
	selectObject.Call(dc, oldB)
	gdi32.NewProc("DeleteObject").Call(p)
	gdi32.NewProc("DeleteObject").Call(b)
}
func paintWorkspace(hwnd, dc uintptr) {
	var r rectangle
	user32.NewProc("GetClientRect").Call(hwnd, uintptr(unsafe.Pointer(&r)))
	fill(dc, r, uiBackground)
	if !drawThemeEnabled {
		return
	}
	w, h := int(r.Right), int(r.Bottom)
	if v := windowViewports[hwnd]; v != nil && v.width > 0 {
		w, h = v.width, v.height
	}
	header := offsetControl(hwnd, uiRect{0, 0, w, 66})
	fill(dc, rectangle{int32(header.x), int32(header.y), int32(header.x + header.w), int32(header.y + header.h)}, uiHeaderBrush)
	g := workspaceBounds(w, h)
	for _, v := range []uiRect{g.left, g.right} {
		card := offsetControl(hwnd, uiRect{v.x - 12, v.y - 8, v.w + 24, g.bottom + 8 - (v.y - 8)})
		rounded(dc, rectangle{int32(card.x), int32(card.y), int32(card.x + card.w), int32(card.y + card.h)}, surfaceColor, outlineColor, 16)
	}
}
func mainStatic(dc, child uintptr) uintptr {
	if app == nil {
		return styleStatic(dc, child, false)
	}
	if drawThemeEnabled && (child == app.controls[ID_BRAND] || child == app.controls[ID_SUBTITLE]) {
		fg := headerText
		if child == app.controls[ID_SUBTITLE] {
			fg = headerSecondary
		}
		setColors(dc, fg, headerColor)
		return uiHeaderBrush
	}
	if child == app.controls[ID_STATUS] {
		setColors(dc, mutedColor, canvasColor)
		return uiBackground
	}
	fg := inkColor
	for _, id := range []int{ID_FUNDS_LABEL, ID_ESSENCE_LABEL, ID_RESULT_LABEL} {
		if child == app.controls[id] {
			fg = mutedColor
		}
	}
	if highContrast {
		return styleStatic(dc, child, child == app.controls[ID_SUMMARY])
	}
	setColors(dc, fg, surfaceColor)
	return uiWhite
}

type drawItem struct {
	ControlType, ControlID, ItemID, Action, State uint32
	Window, DC                                    uintptr
	Rect                                          rectangle
	ItemData                                      uintptr
}

func drawModernButton(parent, lp uintptr) bool {
	if !drawThemeEnabled || lp == 0 {
		return false
	}
	var d drawItem
	kernel32.NewProc("RtlMoveMemory").Call(uintptr(unsafe.Pointer(&d)), lp, unsafe.Sizeof(d))
	if d.ControlType == 2 && parent == window && d.ControlID == ID_RESULTS {
		return drawCatalogRow(d)
	}
	if d.ControlType != 4 {
		return false
	} // ODT_BUTTON
	caption := get(d.Window)
	disabled := d.State&0x4 != 0
	selected := d.State&0x1 != 0
	focused := d.State&0x10 != 0
	bg, fg, edge := surfaceColor, inkColor, outlineColor
	outer := canvasColor
	active := false
	if parent == window && app != nil {
		id := int(d.ControlID)
		if id >= ID_NEW && id <= ID_PDF {
			outer = headerColor
			bg = rgb(39, 57, 76)
			fg = headerText
			edge = rgb(71, 92, 113)
		}
		active = (id == ID_SETUP_PAGE && currentPage == 0) || (id == ID_CATALOG_PAGE && currentPage == 1)
		if id == ID_ADD || id == ID_SKILL || id == ID_CALC || id == ID_SEARCH {
			outer = surfaceColor
		}
	}
	primary := active || caption == "Save" || caption == "Apply" || caption == "Validate" || caption == "Add skill" || caption == "Add selected item" || caption == "Search" || caption == "Use options" || caption == "Use race"
	if primary {
		bg = accentColor
		fg = surfaceColor
		edge = accentColor
	}
	if disabled && !active {
		bg = rgb(224, 230, 236)
		fg = rgb(115, 126, 139)
		edge = bg
	}
	if selected && !disabled {
		if primary {
			bg = accentPressed
		} else {
			bg = rgb(214, 226, 235)
			fg = inkColor
		}
		edge = bg
	}
	b := solid(outer)
	fill(d.DC, d.Rect, b)
	gdi32.NewProc("DeleteObject").Call(b)
	rounded(d.DC, d.Rect, bg, edge, 10)
	setColors(d.DC, fg, bg)
	gdi32.NewProc("SetBkMode").Call(d.DC, 1)
	selectObject := gdi32.NewProc("SelectObject")
	old, _, _ := selectObject.Call(d.DC, uiFonts[0])
	textRect := d.Rect
	textRect.Left += 6
	textRect.Right -= 6
	user32.NewProc("DrawTextW").Call(d.DC, uintptr(unsafe.Pointer(ptr(strings.ReplaceAll(caption, "&&", "&")))), ^uintptr(0), uintptr(unsafe.Pointer(&textRect)), 0x25|0x800|0x8000)
	selectObject.Call(d.DC, old)
	if focused && !disabled {
		r := d.Rect
		r.Left += 3
		r.Top += 3
		r.Right -= 3
		r.Bottom -= 3
		user32.NewProc("DrawFocusRect").Call(d.DC, uintptr(unsafe.Pointer(&r)))
	}
	return true
}
func styleEditColor(dc uintptr) uintptr { setColors(dc, inkColor, surfaceColor); return uiWhite }

// Retain native listbox accessibility, selection, keyboard navigation, scrolling
// and string storage; only presentation is custom-painted.
func catalogListStyle() uint32 {
	style := uint32(WS_BORDER | LBS_NOTIFY | WS_VSCROLL | WS_TABSTOP | 0x0100 | 0x00100000)
	if drawThemeEnabled {
		style |= 0x0010 | 0x0040
	} // OWNERDRAWFIXED, HASSTRINGS
	return style
}
func drawCatalogRow(d drawItem) bool {
	bg, fg, secondary := surfaceColor, inkColor, mutedColor
	if d.ItemID != 0xffffffff && d.ItemID%2 == 1 {
		bg = rgb(247, 249, 252)
	}
	if d.State&1 != 0 {
		bg = rgb(216, 239, 242)
		fg = rgb(0, 69, 80)
		secondary = fg
	}
	b := solid(bg)
	fill(d.DC, d.Rect, b)
	gdi32.NewProc("DeleteObject").Call(b)
	if app == nil || uint64(d.ItemID) >= uint64(len(app.matches)) {
		return true
	}
	item := app.matches[d.ItemID]
	gdi32.NewProc("SetBkMode").Call(d.DC, 1)
	sel := gdi32.NewProc("SelectObject")
	old, _, _ := sel.Call(d.DC, uiFonts[0])
	draw := func(s string, y int32, color uintptr) {
		setColors(d.DC, color, bg)
		r := d.Rect
		r.Left += 10
		r.Right -= 8
		r.Top += y
		r.Bottom = r.Top + 20
		user32.NewProc("DrawTextW").Call(d.DC, uintptr(unsafe.Pointer(ptr(s))), ^uintptr(0), uintptr(unsafe.Pointer(&r)), 0x20|0x800|0x8000)
	}
	draw(item.Name, 3, fg)
	draw(strings.ReplaceAll(item.Kind, "_", " ")+"   /   "+strings.Join(item.Sources, ", "), 22, secondary)
	sel.Call(d.DC, old)
	if d.State&0x10 != 0 {
		r := d.Rect
		r.Left += 1
		r.Top += 1
		r.Right -= 1
		r.Bottom -= 1
		user32.NewProc("DrawFocusRect").Call(d.DC, uintptr(unsafe.Pointer(&r)))
	}
	return true
}
