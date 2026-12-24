package main

// Logical pixel layout, independent of Win32 so geometry is regression tested.
type uiRect struct{ x, y, w, h int }

type workspaceGeometry struct {
	left, right uiRect
	bottom      int
	compact     bool
}

func workspaceBounds(width, height int) workspaceGeometry {
	leftW := max(490, (width-72)*57/100)
	top, bottom := 132, height-44
	compact := height < mainCompactThreshold
	if compact {
		top, bottom = 107, height-30
	}
	return workspaceGeometry{
		left:    uiRect{24, top, leftW, max(1, bottom-top)},
		right:   uiRect{leftW + 48, top, max(1, width-leftW-72), max(1, bottom-top)},
		bottom:  bottom,
		compact: compact,
	}
}

func (g workspaceGeometry) row(normal, compact int) int {
	if g.compact {
		return compact
	}
	return normal
}

func (g workspaceGeometry) catalogResults() uiRect {
	y := g.row(266, 232)
	return uiRect{g.left.x, y, g.left.w, max(50, g.bottom-163-y)}
}

func splitRow(x, y, width, count, gap, height int) []uiRect {
	out := make([]uiRect, count)
	usable := width - (count-1)*gap
	for i := range out {
		start := usable * i / count
		end := usable * (i + 1) / count
		out[i] = uiRect{x + start + i*gap, y, end - start, height}
	}
	return out
}

func fileToolbarBounds(width int) []uiRect {
	x := max(290, width-559)
	var out []uiRect
	for _, w := range []int{62, 70, 64, 100, 108, 100} {
		out = append(out, uiRect{x, 17, w, 34})
		x += w + 6
	}
	return out
}

// The complete workspace layout is also executable on non-Windows hosts.
// Combo rectangles include dropdown height; the visible selection field is 26px.
func workspaceControlRects(width, height, page int) map[int]uiRect {
	rects := make(map[int]uiRect)
	add := func(id, x, y, w, h int) { rects[id] = uiRect{x, y, w, h} }
	g := workspaceBounds(width, height)
	y := g.row
	x, w := g.left.x, g.left.w
	rx, rw := g.right.x, g.right.w
	add(ID_BRAND, 24, 5, 260, 32)
	add(ID_SUBTITLE, 24, 38, 260, 20)
	for i, r := range fileToolbarBounds(width) {
		add([]int{ID_NEW, ID_OPEN, ID_SAVE, ID_IMPORT, ID_HTML, ID_PDF}[i], r.x, r.y, r.w, r.h)
	}

	add(ID_SETUP_PAGE, 24, y(78, 67), 160, y(34, 32))
	add(ID_CATALOG_PAGE, 194, y(78, 67), 140, y(34, 32))
	add(ID_REMOVE, 344, y(78, 67), 166, y(34, 32))
	add(ID_PAGE_TITLE, x, g.left.y, w, 28)
	add(ID_SUMMARY_TITLE, rx, g.right.y, rw, 28)
	metricY, summaryY := y(170, 136), y(286, 247)
	if page == 1 {
		detailsY := y(170, 136)
		detailsH := max(120, (g.bottom-detailsY)*40/100)
		add(ID_ITEM_DETAILS, rx, detailsY, rw, detailsH)
		metricY = detailsY + detailsH + 12
		add(ID_OVERVIEW_LABEL, rx, metricY+64, rw, 23)
		summaryY = metricY + 90
	}
	metrics := splitRow(rx, metricY, rw, 2, 10, 22)
	add(ID_FUNDS_LABEL, metrics[0].x, metricY, metrics[0].w, 20)
	add(ID_FUNDS_VALUE, metrics[0].x, metricY+22, metrics[0].w, 29)
	add(ID_ESSENCE_LABEL, metrics[1].x, metricY, metrics[1].w, 20)
	add(ID_ESSENCE_VALUE, metrics[1].x, metricY+22, metrics[1].w, 29)
	add(ID_SPEND_LINE, rx, y(230, 198), rw, 23)
	add(ID_RESOURCE_LINE, rx, y(257, 222), rw, 23)
	add(ID_SUMMARY, rx, summaryY, rw, max(60, g.bottom-summaryY))
	add(ID_STATUS, 24, height-y(31, 24), width-48, 22)
	nameW := w * 58 / 100
	add(ID_NAME_LABEL, x, y(166, 136), nameW, 20)
	add(ID_NAME, x, y(188, 156), nameW-10, 27)
	add(ID_RACE_LABEL, x+nameW, y(166, 136), w-nameW, 20)
	add(ID_RACE, x+nameW, y(188, 156), w-nameW, 260)
	add(ID_METHOD_LABEL, x, y(228, 191), 117, 20)
	add(ID_METHOD, x+120, y(224, 187), 130, 120)
	add(ID_MAGIC_LABEL, x+260, y(228, 191), 45, 20)
	add(ID_BP_MAGIC, x+305, y(224, 187), w-305, 160)
	for i, r := range splitRow(x, y(262, 218), w, 5, 10, 22) {
		add(ID_PRIORITY_LABEL+i, r.x, r.y, r.w, 20)
		add(ID_PRIORITY+i, r.x, r.y+y(22, 20), r.w, 145)
	}
	for i, r := range splitRow(x, y(262, 218), w, 2, 10, 22) {
		add([]int{ID_BUDGET_LABEL, ID_RESOURCES_LABEL}[i], r.x, r.y, r.w, 20)
		hh := 190
		if i == 0 {
			hh = 27
		}
		add([]int{ID_BP_BUDGET, ID_BP_RESOURCES}[i], r.x, r.y+y(22, 20), r.w, hh)
	}
	add(ID_ATTR_TITLE, x, y(326, 270), w, 23)
	for i, r := range splitRow(x, y(354, 294), w, 6, 10, 22) {
		add(ID_ATTR_LABEL+i, r.x, r.y, r.w, 20)
		add(ID_ATTR+i, r.x, r.y+y(21, 20), r.w-23, y(27, 25))
		add(ID_ATTR_UP+i, r.x+r.w-21, r.y+y(21, 20), 21, 14)
		add(ID_ATTR_DOWN+i, r.x+r.w-21, r.y+y(35, 34), 21, y(13, 11))
		add(ID_ATTR_COST+i, r.x, r.y+y(50, 46), r.w, 18)
	}
	add(ID_SKILL_LABEL, x, y(425, 362), w-345, 20)
	add(ID_BROWSE_SKILLS, x+w-340, y(423, 359), 145, y(23, 24))
	add(ID_SKILLNAME, x, y(446, 384), w-195, 27)
	add(ID_SKILL_RATING_LABEL, x+w-185, y(425, 362), 65, 20)
	add(ID_SKILLRATING, x+w-185, y(446, 384), 43, 27)
	add(ID_SKILLRATING_UP, x+w-140, y(446, 384), 20, 14)
	add(ID_SKILLRATING_DOWN, x+w-140, y(460, 398), 20, 13)
	add(ID_SKILL_COST, x+w-110, y(423, 362), 110, 20)
	add(ID_SKILL, x+w-110, y(446, 384), 110, y(32, 28))
	for i, r := range splitRow(x, y(486, 418), w, 4, 8, y(30, 28)) {
		add([]int{ID_CALC, ID_EDIT_RACE, ID_CUSTOM_RACE, ID_SKILL_LIST}[i], r.x, r.y, r.w, r.h)
	}
	add(ID_OPTIONAL_RULES_LABEL, x, y(524, 448), w, 24)
	add(ID_STRESS_RULES, x, y(550, 451), w/2-6, 26)
	add(ID_ALBINO, x+w/2, y(550, 451), w/2, 26)
	add(ID_ALBINO_FLAW_LABEL, x, y(581, 484), 110, 20)
	add(ID_ALBINO_FLAW, x+115, y(577, 480), w-115, 145)
	sw := w - 190
	add(ID_SEARCH_LABEL, x, y(168, 136), sw, 20)
	add(ID_SEARCHTEXT, x, y(190, 156), sw, 27)
	add(ID_CATEGORY_LABEL, x+sw+10, y(168, 136), 180, 20)
	add(ID_KIND, x+sw+10, y(190, 156), 180, 240)
	add(ID_SEARCH, x, y(226, 192), 110, 30)
	add(ID_RESULT_LABEL, x+120, y(232, 198), w-120, 20)
	rects[ID_RESULTS] = g.catalogResults()
	for i, r := range splitRow(x, g.bottom-154, w, 2, 10, 32) {
		add([]int{ID_DESIGN_WEAPON, ID_DESIGN_VEHICLE}[i], r.x, r.y, r.w, r.h)
	}
	for i, r := range splitRow(x, g.bottom-116, w, 3, 10, 32) {
		add([]int{ID_AREA_KNOWLEDGE, ID_CUSTOM_WEAPON, ID_CUSTOM_VEHICLE}[i], r.x, r.y, r.w, r.h)
	}
	add(ID_GM_APPROVAL, x, g.bottom-76, w/2, 28)
	add(ID_GM_PRICE_LABEL, x+w/2, g.bottom-73, 100, 22)
	add(ID_GM_PRICE, x+w/2+100, g.bottom-76, max(60, w/2-100), 28)
	add(ID_CATALOG_RATING_LABEL, x, g.bottom-74, 105, 22)
	add(ID_CATALOG_RATING, x+112, g.bottom-76, 48, 28)
	add(ID_CATALOG_RATING_UP, x+162, g.bottom-76, 20, 14)
	add(ID_CATALOG_RATING_DOWN, x+162, g.bottom-62, 20, 14)
	add(ID_CATALOG_COST, x+195, g.bottom-74, max(80, w-195), 22)
	add(ID_ADD, x, g.bottom-34, w, 34)
	return rects
}
