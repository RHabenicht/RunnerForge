package main

import (
	"fmt"
	"testing"
)

func TestViewportAtDisplayScales(t *testing.T) {
	// Physical screen dimensions, multiplied into logical 96-DPI pixels.
	// Reserve a taskbar and nonclient title/frame in the logical work area.
	displays := [][2]int{{1024, 768}, {1280, 720}, {1366, 768}, {1920, 1080}, {2560, 1440}, {3840, 2160}, {768, 1366}}
	editorMinimums := [][2]int{{mainMinWidth, mainMinHeight}, {contentsMinWidth, contentsMinHeight}, {raceMinWidth, raceMinHeight}, {quoteMinWidth, quoteMinHeight}}
	for _, res := range displays {
		for _, scale := range []int{100, 125, 150, 175, 200, 225, 250, 300, 350, 400, 450, 500} {
			w, h := res[0]*100/scale-16, res[1]*100/scale-72
			t.Run(fmt.Sprintf("%dx%d-%d%%", res[0], res[1], scale), func(t *testing.T) {
				for _, minimum := range editorMinimums {
					v := fitViewport(w, h, minimum[0], minimum[1], 17, 17, 1<<20, 1<<20)
					if v.width < minimum[0] || v.height < minimum[1] || v.viewWidth <= 0 || v.viewHeight <= 0 {
						t.Fatal(v)
					}
					if v.horizontal != (v.width > v.viewWidth) || v.vertical != (v.height > v.viewHeight) || v.x != v.width-v.viewWidth || v.y != v.height-v.viewHeight {
						t.Fatal("bottom-right unreachable", v)
					}
					// Restoring or maximizing on a larger display resets offsets.
					large := fitViewport(2000, 1200, minimum[0], minimum[1], 17, 17, v.x, v.y)
					if large.horizontal || large.vertical || large.x != 0 || large.y != 0 {
						t.Fatal(large)
					}
				}
			})
		}
	}
	// A common 1366x768 laptop at 125%, with 540+ logical client height,
	// can display the compact main workspace without any page scrolling.
	v := fitViewport(1076, 542, mainMinWidth, mainMinHeight, 17, 17, 0, 0)
	if v.horizontal || v.vertical || !workspaceBounds(v.width, v.height).compact {
		t.Fatal(v)
	}
}

func TestCoupledScrollbarsAndKeyboardReveal(t *testing.T) {
	for _, size := range [][2]int{{970, 530}, {955, 550}} {
		v := fitViewport(size[0], size[1], mainMinWidth, mainMinHeight, 17, 17, 0, 0)
		if !v.horizontal || !v.vertical {
			t.Fatal("one bar must trigger the other", size, v)
		}
	}
	if got := revealOffset(0, 460, 500, 540, 300); got != 200 {
		t.Fatal(got)
	}
	if got := revealOffset(200, 20, 48, 540, 300); got != 20 {
		t.Fatal(got)
	}
	if got := revealOffset(200, 210, 240, 540, 300); got != 200 {
		t.Fatal(got)
	}
	if got := revealOffset(0, 510, 600, 540, 300); got != 240 {
		t.Fatal(got)
	}
}

func intersects(a, b uiRect) bool {
	return a.x < b.x+b.w && b.x < a.x+a.w && a.y < b.y+b.h && b.y < a.y+a.h
}

// Verify the exact control rectangles sent to Win32. Closed combo boxes only
// occupy their selection field; expanded lists are native popups. Optional
// and mutually exclusive controls are tested in their own visible groups.
func TestAdaptiveMainControlRects(t *testing.T) {
	common := []int{ID_BRAND, ID_SUBTITLE, ID_NEW, ID_OPEN, ID_SAVE, ID_IMPORT, ID_HTML, ID_PDF, ID_SETUP_PAGE, ID_CATALOG_PAGE, ID_REMOVE, ID_PAGE_TITLE, ID_SUMMARY_TITLE, ID_FUNDS_LABEL, ID_FUNDS_VALUE, ID_ESSENCE_LABEL, ID_ESSENCE_VALUE, ID_SUMMARY, ID_STATUS}
	setup := []int{ID_NAME_LABEL, ID_NAME, ID_RACE_LABEL, ID_RACE, ID_METHOD_LABEL, ID_METHOD, ID_MAGIC_LABEL, ID_BP_MAGIC, ID_ATTR_TITLE, ID_SKILL_LABEL, ID_BROWSE_SKILLS, ID_SKILLNAME, ID_SKILL_RATING_LABEL, ID_SKILLRATING, ID_SKILLRATING_UP, ID_SKILLRATING_DOWN, ID_SKILL_COST, ID_SKILL, ID_CALC, ID_EDIT_RACE, ID_CUSTOM_RACE, ID_SKILL_LIST, ID_STRESS_RULES, ID_ALBINO, ID_ALBINO_FLAW_LABEL, ID_ALBINO_FLAW, ID_SPEND_LINE, ID_RESOURCE_LINE}
	for i := range 6 {
		setup = append(setup, ID_ATTR_LABEL+i, ID_ATTR+i, ID_ATTR_UP+i, ID_ATTR_DOWN+i, ID_ATTR_COST+i)
	}
	priority := []int{}
	combos := map[int]bool{ID_RACE: true, ID_METHOD: true, ID_BP_MAGIC: true, ID_BP_RESOURCES: true, ID_ALBINO_FLAW: true, ID_KIND: true}
	for i := range 5 {
		priority = append(priority, ID_PRIORITY_LABEL+i, ID_PRIORITY+i)
		combos[ID_PRIORITY+i] = true
	}
	bp := []int{ID_BUDGET_LABEL, ID_BP_BUDGET, ID_RESOURCES_LABEL, ID_BP_RESOURCES}
	catalog := []int{ID_ITEM_DETAILS, ID_OVERVIEW_LABEL, ID_SEARCH_LABEL, ID_SEARCHTEXT, ID_CATEGORY_LABEL, ID_KIND, ID_SEARCH, ID_RESULT_LABEL, ID_RESULTS, ID_DESIGN_WEAPON, ID_DESIGN_VEHICLE, ID_AREA_KNOWLEDGE, ID_CUSTOM_WEAPON, ID_CUSTOM_VEHICLE, ID_ADD}
	gm := []int{ID_GM_APPROVAL, ID_GM_PRICE_LABEL, ID_GM_PRICE}
	rating := []int{ID_CATALOG_RATING_LABEL, ID_CATALOG_RATING, ID_CATALOG_RATING_UP, ID_CATALOG_RATING_DOWN, ID_CATALOG_COST}
	for _, size := range [][2]int{{960, 540}, {1076, 542}, {960, 649}, {960, 650}, {1200, 720}, {1920, 1000}, {2560, 1440}} {
		for _, scenario := range []struct {
			page         int
			group, extra []int
		}{{0, setup, bp}, {0, setup, priority}, {1, catalog, gm}, {1, catalog, rating}} {
			w, h := size[0], size[1]
			ids := append(append(append([]int{}, common...), scenario.group...), scenario.extra...)
			if scenario.page == 0 && h >= mainCompactThreshold {
				ids = append(ids, ID_OPTIONAL_RULES_LABEL)
			}
			rects := workspaceControlRects(w, h, scenario.page)
			for i, id := range ids {
				r, ok := rects[id]
				if combos[id] {
					r.h = 26
				}
				if !ok || r.w < 1 || r.h < 1 || r.x < 0 || r.y < 0 || r.x+r.w > w || r.y+r.h > h {
					t.Fatalf("%v, page %d: control %d outside canvas: %+v", size, scenario.page, id, r)
				}
				for _, other := range ids[:i] {
					q := rects[other]
					if combos[other] {
						q.h = 26
					}
					if intersects(r, q) {
						t.Fatalf("%v page %d: controls %d and %d overlap: %+v %+v", size, scenario.page, id, other, r, q)
					}
				}
			}
		}
	}
}
