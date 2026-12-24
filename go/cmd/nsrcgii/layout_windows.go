//go:build windows

package main

import "unsafe"

type rectangle struct{ Left, Top, Right, Bottom int32 }

func workArea() rectangle {
	r := rectangle{0, 0, 1200, 800}
	user32.NewProc("SystemParametersInfoW").Call(0x0030, 0, uintptr(unsafe.Pointer(&r)), 0)
	return r
}

type monitorInfo struct {
	Size          uint32
	Monitor, Work rectangle
	Flags         uint32
}

func monitorWorkArea(hwnd uintptr) rectangle {
	h, _, _ := user32.NewProc("MonitorFromWindow").Call(hwnd, 2) // MONITOR_DEFAULTTONEAREST
	info := monitorInfo{Size: uint32(unsafe.Sizeof(monitorInfo{}))}
	if h != 0 {
		if ok, _, _ := user32.NewProc("GetMonitorInfoW").Call(h, uintptr(unsafe.Pointer(&info))); ok != 0 {
			return info.Work
		}
	}
	return workArea()
}

func editorWindowBounds(owner uintptr, width, height int) uiRect {
	b := monitorWorkArea(owner)
	availableW, availableH := int(b.Right-b.Left), int(b.Bottom-b.Top)
	width, height = min(width, availableW), min(height, availableH)
	return uiRect{int(b.Left) + (availableW-width)/2, int(b.Top) + (availableH-height)/2, width, height}
}

type minMaxInfo struct{ Reserved, MaxSize, MaxPosition, MinTrackSize, MaxTrackSize point }

var currentPage int
var mainCompact bool
var uiFonts [4]uintptr
var uiBackground uintptr
var uiWhite uintptr

func makeUIFont(size, weight int) uintptr {
	f, _, _ := gdi32.NewProc("CreateFontW").Call(uintptr(int32(-size)), 0, 0, 0, uintptr(weight), 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(ptr("Segoe UI"))))
	return f
}
func initUIStyle() {
	if uiFonts[0] != 0 {
		return
	}
	configureContrast()
	uiFonts = [4]uintptr{makeUIFont(15, 400), makeUIFont(20, 600), makeUIFont(27, 700), makeUIFont(23, 600)}
	uiBackground = solid(canvasColor)
	uiWhite = solid(surfaceColor)
	uiHeaderBrush = solid(headerColor)
}
func setUIFont(hwnd uintptr, level int) {
	f := uiFonts[level]
	if f == 0 {
		f, _, _ = procStock.Call(17)
	}
	send(hwnd, WM_SETFONT, f, 1)
}
func styleStatic(dc, child uintptr, summary bool) uintptr {
	color := inkColor
	brush := uiBackground
	bg := canvasColor
	if summary {
		brush = uiWhite
		bg = surfaceColor
		color = inkColor
	}
	gdi32.NewProc("SetTextColor").Call(dc, color)
	gdi32.NewProc("SetBkColor").Call(dc, bg)
	return brush
}
func place(hwnd uintptr, r uiRect) {
	if hwnd != 0 {
		parent, _, _ := user32.NewProc("GetParent").Call(hwnd)
		r = offsetControl(parent, r)
		user32.NewProc("MoveWindow").Call(hwnd, uintptr(r.x), uintptr(r.y), uintptr(max(1, r.w)), uintptr(max(1, r.h)), 1)
	}
}
func mainVisible(id int, visible bool) {
	s := uintptr(0)
	if visible {
		s = SW_SHOW
	}
	procShow.Call(app.controls[id], s)
}
func refreshMainPage() {
	if app == nil || app.controls[ID_PAGE_TITLE] == 0 {
		return
	}
	setup := currentPage == 0
	for _, id := range []int{ID_NAME, ID_RACE, ID_NAME_LABEL, ID_RACE_LABEL, ID_METHOD, ID_METHOD_LABEL, ID_BP_MAGIC, ID_MAGIC_LABEL, ID_ATTR_TITLE, ID_SKILL_LABEL, ID_SKILLNAME, ID_SKILL_RATING_LABEL, ID_SKILLRATING, ID_SKILLRATING_UP, ID_SKILLRATING_DOWN, ID_SKILL_COST, ID_SKILL, ID_BROWSE_SKILLS, ID_CALC, ID_EDIT_RACE, ID_CUSTOM_RACE, ID_SKILL_LIST, ID_STRESS_RULES, ID_ALBINO, ID_SPEND_LINE, ID_RESOURCE_LINE} {
		mainVisible(id, setup)
	}
	mainVisible(ID_OPTIONAL_RULES_LABEL, setup && !mainCompact)
	albino := setup && send(app.controls[ID_ALBINO], BM_GETCHECK, 0, 0) == BST_CHECKED
	mainVisible(ID_ALBINO_FLAW_LABEL, albino)
	mainVisible(ID_ALBINO_FLAW, albino)
	bp := comboVal(ID_METHOD) == "Build Points"
	for i := range pri {
		mainVisible(ID_PRIORITY+i, setup && !bp)
		mainVisible(ID_PRIORITY_LABEL+i, setup && !bp)
	}
	for _, id := range []int{ID_BP_BUDGET, ID_BP_RESOURCES, ID_BUDGET_LABEL, ID_RESOURCES_LABEL} {
		mainVisible(id, setup && bp)
	}
	for i := range attrs {
		mainVisible(ID_ATTR+i, setup)
		mainVisible(ID_ATTR_LABEL+i, setup)
		mainVisible(ID_ATTR_UP+i, setup)
		mainVisible(ID_ATTR_DOWN+i, setup)
		mainVisible(ID_ATTR_COST+i, setup)
	}
	for _, id := range []int{ID_SEARCHTEXT, ID_KIND, ID_SEARCH, ID_ADD, ID_RESULTS, ID_SEARCH_LABEL, ID_CATEGORY_LABEL, ID_RESULT_LABEL, ID_CUSTOM_WEAPON, ID_CUSTOM_VEHICLE, ID_DESIGN_WEAPON, ID_DESIGN_VEHICLE, ID_AREA_KNOWLEDGE, ID_ITEM_DETAILS, ID_OVERVIEW_LABEL} {
		mainVisible(id, !setup)
	}
	app.refreshCatalogSelection()
	if setup {
		set(app.controls[ID_PAGE_TITLE], "Character setup")
		set(app.controls[ID_SUMMARY_TITLE], "Character overview")
	} else {
		set(app.controls[ID_PAGE_TITLE], "Find skills, gear, magic and vehicles")
		set(app.controls[ID_SUMMARY_TITLE], "Selected item")
	}
	enable := user32.NewProc("EnableWindow")
	for i, id := range []int{ID_SETUP_PAGE, ID_CATALOG_PAGE} {
		v := uintptr(1)
		if i == currentPage {
			v = 0
		}
		enable.Call(app.controls[id], v)
	}
}
func resizeMain(width, height int) {
	if app == nil || width < 1 || height < 1 {
		return
	}
	mainCompact = workspaceBounds(width, height).compact
	for id, r := range workspaceControlRects(width, height, currentPage) {
		place(app.controls[id], r)
	}
	mainVisible(ID_OPTIONAL_RULES_LABEL, currentPage == 0 && !mainCompact)
}
func layoutCurrentWindow() {
	v, ok := beginViewport(window, mainMinWidth, mainMinHeight, layoutCurrentWindow)
	if !ok {
		return
	}
	defer endViewport(window, v)
	resizeMain(v.width, v.height)
}

// Record editor retains its existing control IDs and application semantics.
func layoutContentFields() {
	hwnd := contentsFields[200]
	if hwnd == 0 {
		return
	}
	v, ok := beginViewport(hwnd, contentsMinWidth, contentsMinHeight, layoutContentFields)
	if !ok {
		return
	}
	defer endViewport(hwnd, v)
	w, h := v.width, v.height
	x := max(245, w*28/100)
	right := w - x - 24
	left := x - 36
	place(contentsFields[1], uiRect{18, 18, left, 300})
	listHeight := h - 126
	if contentsGroup == "Skill list" {
		listHeight = h - 240
	} else if (contentsGroup == "Skills" && !app.char.Career) || contentsGroup == "Detailed lifestyle" || designGroup() {
		listHeight = h - 180
	}
	place(contentsFields[2], uiRect{18, 62, left, max(80, listHeight)})
	place(contentsFields[116], uiRect{18, h - 112, left, 54})
	if contentsGroup == "Detailed lifestyle" || designGroup() {
		for id := 10; id <= 17; id++ {
			col, row := (id-10)%2, (id-10)/2
			x0 := x + col*(right+12)/2
			width := (right - 12) / 2
			y0 := 26 + row*87
			place(contentsLabels[id], uiRect{x0, y0, width, 25})
			place(contentsFields[id], uiRect{x0, y0 + 27, width, 30})
		}
		if designGroup() {
			place(contentsFields[120], uiRect{x, 394, right, 30})
			place(contentsFields[109], uiRect{x, 434, right, 30})
		}
		for i, field := range splitRow(18, h-44, w-36, 4, 10, 32) {
			place(contentsFields[100+i], field)
		}
		return
	}
	// Responsive vertical spacing for all record types, with extra space for deck quotes.
	bottom := h - 56
	stride := min(58, max(40, (bottom-170)/6))
	for id := 10; id <= 14; id++ {
		y := 18 + (id-10)*stride
		place(contentsLabels[id], uiRect{x, y, right, 21})
		place(contentsFields[id], uiRect{x, y + 22, right, 26})
	}
	if contentsGroup == "Skills" && !app.char.Career {
		y := 18 + stride
		place(contentsFields[11], uiRect{x, y + 22, right - 24, 26})
		place(contentsFields[117], uiRect{x + right - 22, y + 22, 22, 14})
		place(contentsFields[118], uiRect{x + right - 22, y + 36, 22, 12})
	}
	for i, id := range []int{114, 115} {
		y := 18 + (i+1)*stride
		place(contentsFields[id], uiRect{x, y + 22, right, 240})
	}
	y := 18 + 5*stride
	notesH := max(52, bottom-y-138)
	place(contentsLabels[15], uiRect{x, y, right, 20})
	place(contentsFields[15], uiRect{x, y + 22, right, notesH})
	rowY := y + 22 + notesH + 10
	if contentsGroup == "Cyberdeck loadout" {
		place(contentsLabels[16], uiRect{x, rowY, right, 20})
		place(contentsFields[16], uiRect{x, rowY + 21, 100, 26})
		place(contentsFields[106], uiRect{x + 112, rowY + 18, right - 112, 30})
		rowY += 50
		place(contentsLabels[17], uiRect{x, rowY, right, 20})
		place(contentsFields[17], uiRect{x, rowY + 21, right, 26})
	} else {
		for i, field := range splitRow(x, rowY, right, 2, 12, 26) {
			id := 16 + i
			place(contentsLabels[id], uiRect{field.x, field.y, field.w, 20})
			place(contentsFields[id], uiRect{field.x, field.y + 21, field.w, 26})
		}
	}
	for i, field := range splitRow(x, bottom-32, right, 2, 12, 28) {
		place(contentsFields[104+i], field)
	}
	place(contentsFields[119], uiRect{x + (right+12)/2, bottom - 32, (right - 12) / 2, 28})
	place(contentsFields[109], uiRect{x, bottom - 32, right, 28})
	if contentsGroup == "Skill list" {
		for i, field := range splitRow(18, h-154, w-36, 3, 12, 32) {
			place(contentsFields[[]int{107, 108, 113}[i]], field)
		}
		place(contentsFields[112], uiRect{18, h - 111, left, 25})
		place(contentsFields[111], uiRect{x, h - 113, right, 120})
	}
	for i, field := range splitRow(18, h-44, w-36, 4, 10, 32) {
		place(contentsFields[100+i], field)
	}
}
