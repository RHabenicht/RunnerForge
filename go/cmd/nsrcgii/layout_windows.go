//go:build windows

package main

import "unsafe"

type rectangle struct{ Left, Top, Right, Bottom int32 }

func workArea() rectangle {
	r := rectangle{0, 0, 1200, 800}
	user32.NewProc("SystemParametersInfoW").Call(0x0030, 0, uintptr(unsafe.Pointer(&r)), 0)
	return r
}

type minMaxInfo struct{ Reserved, MaxSize, MaxPosition, MinTrackSize, MaxTrackSize point }

const (
	ID_SETUP_PAGE           = 113
	ID_CATALOG_PAGE         = 114
	ID_BRAND                = 300
	ID_SUBTITLE             = 301
	ID_PAGE_TITLE           = 302
	ID_SUMMARY_TITLE        = 303
	ID_NAME_LABEL           = 310
	ID_RACE_LABEL           = 311
	ID_METHOD_LABEL         = 312
	ID_BUDGET_LABEL         = 313
	ID_MAGIC_LABEL          = 314
	ID_RESOURCES_LABEL      = 315
	ID_PRIORITY_LABEL       = 320
	ID_ATTR_LABEL           = 330
	ID_ATTR_TITLE           = 336
	ID_SKILL_LABEL          = 337
	ID_SKILL_RATING_LABEL   = 338
	ID_STATUS               = 340
	ID_SEARCH_LABEL         = 341
	ID_CATEGORY_LABEL       = 342
	ID_RESULT_LABEL         = 343
	ID_FUNDS_LABEL          = 344
	ID_FUNDS_VALUE          = 345
	ID_ESSENCE_LABEL        = 346
	ID_ESSENCE_VALUE        = 347
	ID_OPTIONAL_RULES_LABEL = 348
	ID_STRESS_RULES         = 349
	ID_GM_APPROVAL          = 350
	ID_GM_PRICE_LABEL       = 351
	ID_GM_PRICE             = 352
	ID_CUSTOM_WEAPON        = 353
	ID_CUSTOM_VEHICLE       = 354
	ID_SKILL_LIST           = 355
	ID_AREA_KNOWLEDGE       = 356
	ID_BROWSE_SKILLS        = 357
	ID_ITEM_DETAILS         = 358
	ID_OVERVIEW_LABEL       = 359
	ID_CATALOG_RATING_LABEL = 360
	ID_CATALOG_RATING       = 361
	ID_CATALOG_RATING_UP    = 362
	ID_CATALOG_RATING_DOWN  = 363
	ID_CATALOG_COST         = 364
	ID_ATTR_COST            = 370
	ID_SKILL_COST           = 376
	ID_SPEND_LINE           = 377
	ID_RESOURCE_LINE        = 378
	ID_ALBINO               = 379
	ID_ALBINO_FLAW_LABEL    = 380
	ID_ALBINO_FLAW          = 381
	ID_DESIGN_WEAPON        = 382
	ID_DESIGN_VEHICLE       = 383
)

var currentPage int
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
		user32.NewProc("MoveWindow").Call(hwnd, uintptr(r.x), uintptr(r.y), uintptr(max(1, r.w)), uintptr(max(1, r.h)), 1)
	}
}
func mainPlace(id, x, y, w, h int) { place(app.controls[id], uiRect{x, y, w, h}) }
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
	for _, id := range []int{ID_NAME, ID_RACE, ID_NAME_LABEL, ID_RACE_LABEL, ID_METHOD, ID_METHOD_LABEL, ID_BP_MAGIC, ID_MAGIC_LABEL, ID_ATTR_TITLE, ID_SKILL_LABEL, ID_SKILLNAME, ID_SKILL_RATING_LABEL, ID_SKILLRATING, ID_SKILLRATING_UP, ID_SKILLRATING_DOWN, ID_SKILL_COST, ID_SKILL, ID_BROWSE_SKILLS, ID_CALC, ID_EDIT_RACE, ID_CUSTOM_RACE, ID_SKILL_LIST, ID_OPTIONAL_RULES_LABEL, ID_STRESS_RULES, ID_ALBINO, ID_SPEND_LINE, ID_RESOURCE_LINE} {
		mainVisible(id, setup)
	}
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
	g := workspaceBounds(width, height)
	x, w := g.left.x, g.left.w
	rx, rw := g.right.x, g.right.w
	mainPlace(ID_BRAND, 24, 5, 260, 32)
	mainPlace(ID_SUBTITLE, 24, 38, 260, 20)
	for i, r := range fileToolbarBounds(width) {
		mainPlace([]int{ID_NEW, ID_OPEN, ID_SAVE, ID_IMPORT, ID_HTML, ID_PDF}[i], r.x, r.y, r.w, r.h)
	}

	mainPlace(ID_SETUP_PAGE, 24, 78, 160, 34)
	mainPlace(ID_CATALOG_PAGE, 194, 78, 140, 34)
	mainPlace(ID_REMOVE, 344, 78, 166, 34)
	mainPlace(ID_PAGE_TITLE, x, 132, w, 28)
	mainPlace(ID_SUMMARY_TITLE, rx, 132, rw, 28)
	metricY, summaryY := 170, 286
	if currentPage == 1 {
		detailsH := max(120, (g.bottom-170)*40/100)
		mainPlace(ID_ITEM_DETAILS, rx, 170, rw, detailsH)
		metricY = 170 + detailsH + 12
		mainPlace(ID_OVERVIEW_LABEL, rx, metricY+64, rw, 23)
		summaryY = metricY + 90
	}
	metrics := splitRow(rx, metricY, rw, 2, 10, 22)
	mainPlace(ID_FUNDS_LABEL, metrics[0].x, metricY, metrics[0].w, 20)
	mainPlace(ID_FUNDS_VALUE, metrics[0].x, metricY+22, metrics[0].w, 29)
	mainPlace(ID_ESSENCE_LABEL, metrics[1].x, metricY, metrics[1].w, 20)
	mainPlace(ID_ESSENCE_VALUE, metrics[1].x, metricY+22, metrics[1].w, 29)
	mainPlace(ID_SPEND_LINE, rx, 230, rw, 23)
	mainPlace(ID_RESOURCE_LINE, rx, 257, rw, 23)
	mainPlace(ID_SUMMARY, rx, summaryY, rw, max(60, g.bottom-summaryY))
	mainPlace(ID_STATUS, 24, height-31, width-48, 22)
	nameW := w * 58 / 100
	mainPlace(ID_NAME_LABEL, x, 166, nameW, 20)
	mainPlace(ID_NAME, x, 188, nameW-10, 27)
	mainPlace(ID_RACE_LABEL, x+nameW, 166, w-nameW, 20)
	mainPlace(ID_RACE, x+nameW, 188, w-nameW, 260)
	mainPlace(ID_METHOD_LABEL, x, 228, 117, 20)
	mainPlace(ID_METHOD, x+120, 224, 130, 120)
	mainPlace(ID_MAGIC_LABEL, x+260, 228, 45, 20)
	mainPlace(ID_BP_MAGIC, x+305, 224, w-305, 160)
	for i, r := range splitRow(x, 262, w, 5, 10, 22) {
		mainPlace(ID_PRIORITY_LABEL+i, r.x, r.y, r.w, 20)
		mainPlace(ID_PRIORITY+i, r.x, r.y+22, r.w, 145)
	}
	for i, r := range splitRow(x, 262, w, 2, 10, 22) {
		mainPlace([]int{ID_BUDGET_LABEL, ID_RESOURCES_LABEL}[i], r.x, r.y, r.w, 20)
		hh := 190
		if i == 0 {
			hh = 27
		}
		mainPlace([]int{ID_BP_BUDGET, ID_BP_RESOURCES}[i], r.x, r.y+22, r.w, hh)
	}
	mainPlace(ID_ATTR_TITLE, x, 326, w, 23)
	for i, r := range splitRow(x, 354, w, 6, 10, 22) {
		mainPlace(ID_ATTR_LABEL+i, r.x, r.y, r.w, 20)
		mainPlace(ID_ATTR+i, r.x, r.y+21, r.w-23, 27)
		mainPlace(ID_ATTR_UP+i, r.x+r.w-21, r.y+21, 21, 14)
		mainPlace(ID_ATTR_DOWN+i, r.x+r.w-21, r.y+35, 21, 13)
		mainPlace(ID_ATTR_COST+i, r.x, r.y+50, r.w, 18)
	}
	mainPlace(ID_SKILL_LABEL, x, 425, w-345, 20)
	mainPlace(ID_BROWSE_SKILLS, x+w-340, 417, 145, 28)
	mainPlace(ID_SKILLNAME, x, 446, w-195, 27)
	mainPlace(ID_SKILL_RATING_LABEL, x+w-185, 425, 65, 20)
	mainPlace(ID_SKILLRATING, x+w-185, 446, 43, 27)
	mainPlace(ID_SKILLRATING_UP, x+w-140, 446, 20, 14)
	mainPlace(ID_SKILLRATING_DOWN, x+w-140, 460, 20, 13)
	mainPlace(ID_SKILL_COST, x+w-110, 423, 110, 20)
	mainPlace(ID_SKILL, x+w-110, 446, 110, 32)
	for i, r := range splitRow(x, 486, w, 4, 8, 30) {
		mainPlace([]int{ID_CALC, ID_EDIT_RACE, ID_CUSTOM_RACE, ID_SKILL_LIST}[i], r.x, r.y, r.w, r.h)
	}
	mainPlace(ID_OPTIONAL_RULES_LABEL, x, 524, w, 24)
	mainPlace(ID_STRESS_RULES, x, 550, w/2-6, 26)
	mainPlace(ID_ALBINO, x+w/2, 550, w/2, 26)
	mainPlace(ID_ALBINO_FLAW_LABEL, x, 581, 110, 20)
	mainPlace(ID_ALBINO_FLAW, x+115, 577, w-115, 145)
	sw := w - 190
	mainPlace(ID_SEARCH_LABEL, x, 168, sw, 20)
	mainPlace(ID_SEARCHTEXT, x, 190, sw, 27)
	mainPlace(ID_CATEGORY_LABEL, x+sw+10, 168, 180, 20)
	mainPlace(ID_KIND, x+sw+10, 190, 180, 240)
	mainPlace(ID_SEARCH, x, 226, 110, 30)
	mainPlace(ID_RESULT_LABEL, x+120, 232, w-120, 20)
	mainPlace(ID_RESULTS, x, 266, w, max(50, g.bottom-429))
	for i, r := range splitRow(x, g.bottom-154, w, 2, 10, 32) {
		mainPlace([]int{ID_DESIGN_WEAPON, ID_DESIGN_VEHICLE}[i], r.x, r.y, r.w, r.h)
	}
	for i, r := range splitRow(x, g.bottom-116, w, 3, 10, 32) {
		mainPlace([]int{ID_AREA_KNOWLEDGE, ID_CUSTOM_WEAPON, ID_CUSTOM_VEHICLE}[i], r.x, r.y, r.w, r.h)
	}
	mainPlace(ID_GM_APPROVAL, x, g.bottom-76, w/2, 28)
	mainPlace(ID_GM_PRICE_LABEL, x+w/2, g.bottom-73, 100, 22)
	mainPlace(ID_GM_PRICE, x+w/2+100, g.bottom-76, max(60, w/2-100), 28)
	mainPlace(ID_CATALOG_RATING_LABEL, x, g.bottom-74, 105, 22)
	mainPlace(ID_CATALOG_RATING, x+112, g.bottom-76, 48, 28)
	mainPlace(ID_CATALOG_RATING_UP, x+162, g.bottom-76, 20, 14)
	mainPlace(ID_CATALOG_RATING_DOWN, x+162, g.bottom-62, 20, 14)
	mainPlace(ID_CATALOG_COST, x+195, g.bottom-74, max(80, w-195), 22)
	mainPlace(ID_ADD, x, g.bottom-34, w, 34)
}
func layoutCurrentWindow() {
	var r rectangle
	user32.NewProc("GetClientRect").Call(window, uintptr(unsafe.Pointer(&r)))
	resizeMain(int(r.Right), int(r.Bottom))
}

// Record editor retains its existing control IDs and application semantics.
func layoutContentFields() {
	hwnd := contentsFields[200]
	if hwnd == 0 {
		return
	}
	var r rectangle
	user32.NewProc("GetClientRect").Call(hwnd, uintptr(unsafe.Pointer(&r)))
	w, h := int(r.Right), int(r.Bottom)
	if w < 1 || h < 1 {
		return
	}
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
