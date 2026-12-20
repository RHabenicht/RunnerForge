//go:build windows

package main

import (
	"nsrcgii/srcapp"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"unsafe"
)

func TestNativeWorkspaceNavigationAndQuote(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	t.Setenv("APPDATA", t.TempDir())
	inst, _, _ := procModule.Call(0)
	class := ptr("RunnerForgeWorkspaceTest")
	wc := wndclassex{WndProc: syscall.NewCallback(wndProc), Instance: inst, Background: 7, ClassName: class}
	wc.CbSize = uint32(unsafe.Sizeof(wc))
	if ok, _, err := procReg.Call(uintptr(unsafe.Pointer(&wc))); ok == 0 {
		t.Fatal(err)
	}
	hwnd, _, err := procCreate.Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(ptr(title))), WS_OVERLAPPEDWINDOW, 0, 0, 1100, 760, 0, 0, inst, 0)
	if hwnd == 0 {
		t.Fatal(err)
	}
	defer procDestroy.Call(hwnd)
	isShown := func(id int) bool {
		v, _, _ := user32.NewProc("GetWindowLongW").Call(app.controls[id], ^uintptr(15))
		return v&WS_VISIBLE != 0
	}
	if !isShown(ID_NAME) || isShown(ID_RESULTS) || !isShown(ID_BP_MAGIC) {
		t.Fatal("initial setup visibility")
	}
	if !isShown(ID_STRESS_RULES) || app.char.StressRules || send(app.controls[ID_STRESS_RULES], BM_GETCHECK, 0, 0) != 0 {
		t.Fatal("optional Stress rules must initially be unchecked")
	}
	if !isShown(ID_ALBINO) || isShown(ID_ALBINO_FLAW) || app.char.Albino {
		t.Fatal("Albino option must start unchecked with its Flaw choice hidden")
	}
	send(app.controls[ID_ALBINO], 0x00f5, 0, 0) // BM_CLICK
	if !isShown(ID_ALBINO_FLAW) || app.char.Albino || !strings.Contains(get(app.controls[ID_SUMMARY]), "Choose one required Albino Flaw") {
		t.Fatal("Albino draft did not show its required free Flaw")
	}
	selectCombo(ID_ALBINO_FLAW, "Sensitive System")
	send(hwnd, WM_COMMAND, uintptr(ID_ALBINO_FLAW|CBN_SELCHANGE<<16), 0)
	if !strings.Contains(get(app.controls[ID_SUMMARY]), "required Flaw: Sensitive System") || app.char.Albino {
		t.Fatal("Albino Flaw preview changed the character before Apply")
	}
	app.update()
	if !app.char.Albino || app.char.AlbinoFlaw != "Sensitive System" || app.char.EffectiveAttribute("Willpower") != 2 {
		t.Fatal("Albino selection did not apply the saved Willpower and free Flaw")
	}
	send(app.controls[ID_ALBINO], 0x00f5, 0, 0)
	app.update()
	if app.char.Albino || app.char.AlbinoFlaw != "" || isShown(ID_ALBINO_FLAW) {
		t.Fatal("unchecking Albino did not clear its setting and Flaw")
	}
	send(app.controls[ID_STRESS_RULES], 0x00f5, 0, 0) // BM_CLICK
	if !app.char.StressRules || !app.dirty {
		t.Fatal("Stress checkbox did not update character")
	}
	app.populate()
	if send(app.controls[ID_STRESS_RULES], BM_GETCHECK, 0, 0) != BST_CHECKED {
		t.Fatal("saved setting not populated")
	}
	send(app.controls[ID_STRESS_RULES], 0x00f5, 0, 0)
	if app.char.StressRules {
		t.Fatal("Stress checkbox did not switch off")
	}
	if get(app.controls[ID_ESSENCE_VALUE]) != "6.00" || get(app.controls[ID_FUNDS_VALUE]) == "" {
		t.Fatal("overview totals missing")
	}
	set(app.controls[ID_ATTR], "4")
	if app.char.Attributes["Body"] != 1 || get(app.controls[ID_ATTR_COST]) != "4 pts" || !strings.Contains(get(app.controls[ID_SPEND_LINE]), "Attributes 9 / 27") {
		t.Fatal("typing an attribute should preview its cost without applying the draft")
	}
	send(hwnd, WM_COMMAND, ID_ATTR_UP, 0)
	if get(app.controls[ID_ATTR]) != "5" || !strings.Contains(get(app.controls[ID_SPEND_LINE]), "Attributes 10 / 27") {
		t.Fatal("attribute increment did not update the spend preview")
	}
	set(app.controls[ID_ATTR], "1")
	if drawThemeEnabled {
		style, _, _ := user32.NewProc("GetWindowLongW").Call(app.controls[ID_SAVE], ^uintptr(15))
		if style&0xf != 0xb {
			t.Fatal("Save is not owner-drawn")
		}
		style, _, _ = user32.NewProc("GetWindowLongW").Call(app.controls[ID_RESULTS], ^uintptr(15))
		if style&0x50 != 0x50 || send(app.controls[ID_RESULTS], 0x01a1, 0, 0) != 44 {
			t.Fatal("catalog row style")
		}
	}
	selectCombo(ID_METHOD, "Build Points")
	send(hwnd, WM_COMMAND, uintptr(ID_METHOD|CBN_SELCHANGE<<16), 0)
	if !isShown(ID_BP_BUDGET) || isShown(ID_PRIORITY) || !isShown(ID_BP_MAGIC) {
		t.Fatal("BP visibility")
	}
	if app.char.BuildPoints != nil || !strings.Contains(get(app.controls[ID_SPEND_LINE]), "Attr 12 BP") || !strings.Contains(get(app.controls[ID_SPEND_LINE]), "Total 12/120 BP") {
		t.Fatal("Build Point draft was not previewed independently of the character")
	}
	selectCombo(ID_BP_RESOURCES, "20000")
	send(hwnd, WM_COMMAND, uintptr(ID_BP_RESOURCES|CBN_SELCHANGE<<16), 0)
	if get(app.controls[ID_FUNDS_VALUE]) != "¥20000" || !strings.Contains(get(app.controls[ID_RESOURCE_LINE]), "¥20000") {
		t.Fatal("resource tier change did not update the spend preview")
	}
	selectCombo(ID_BP_RESOURCES, "5000")
	send(hwnd, WM_COMMAND, uintptr(ID_BP_RESOURCES|CBN_SELCHANGE<<16), 0)
	set(app.controls[ID_SKILLNAME], "Pistols")
	set(app.controls[ID_SKILLRATING], "4")
	if get(app.controls[ID_SKILL_COST]) != "Cost: 7 pts" {
		t.Fatal("skill rating cost did not respond to typing")
	}
	send(hwnd, WM_COMMAND, ID_SKILLRATING_UP, 0)
	if get(app.controls[ID_SKILLRATING]) != "5" || get(app.controls[ID_SKILL_COST]) != "Cost: 9 pts" {
		t.Fatal("skill increment did not recalculate cost")
	}
	set(app.controls[ID_SKILLNAME], "")
	set(app.controls[ID_SKILLRATING], "1")
	set(app.controls[ID_NAME], "Navigation check")
	send(hwnd, WM_COMMAND, ID_CATALOG_PAGE, 0)
	if !isShown(ID_RESULTS) || isShown(ID_NAME) || isShown(ID_STRESS_RULES) || !isShown(ID_SUMMARY) || !isShown(ID_ITEM_DETAILS) || app.char.Name != "Navigation check" {
		t.Fatal("catalog navigation")
	}
	var detailsBounds rectangle
	user32.NewProc("GetWindowRect").Call(app.controls[ID_ITEM_DETAILS], uintptr(unsafe.Pointer(&detailsBounds)))
	if detailsBounds.Right-detailsBounds.Left < 250 || detailsBounds.Bottom-detailsBounds.Top < 120 {
		t.Fatal("catalog details were not laid out after navigation", detailsBounds)
	}
	if isShown(ID_CATALOG_RATING) || get(app.controls[ID_ADD]) != "Select an item to add" {
		t.Fatal("empty selection should explain the next action")
	}
	selectCatalogKind("skills")
	set(app.controls[ID_SEARCHTEXT], "Sorcery")
	send(hwnd, WM_COMMAND, uintptr(ID_KIND|CBN_SELCHANGE<<16), 0)
	index := -1
	for i, item := range app.matches {
		if item.Name == "Sorcery" {
			index = i
			break
		}
	}
	if index < 0 {
		t.Fatal("live skill search did not find Sorcery")
	}
	send(app.controls[ID_RESULTS], 0x0186, uintptr(index), 0) // LB_SETCURSEL
	send(hwnd, WM_COMMAND, uintptr(ID_RESULTS|1<<16), 0)
	if !isShown(ID_CATALOG_RATING) || !strings.Contains(get(app.controls[ID_ITEM_DETAILS]), "Linked attribute: Willpower") {
		t.Fatal("selected skill rating or linked attribute missing")
	}
	set(app.controls[ID_CATALOG_RATING], "4")
	app.perform(ID_ADD)
	if len(app.char.Skills) != 1 || app.char.Skills[0].Name != "Sorcery" || app.char.Skills[0].Rating != 4 {
		t.Fatalf("selected skill rating was not applied: %+v", app.char.Skills)
	}
	app.char.Skills = nil
	app.perform(ID_SEARCH)
	if get(app.controls[ID_SEARCHTEXT]) != "" || catalogKind() != "all" || isShown(ID_CATALOG_RATING) {
		t.Fatal("clear search did not reset catalog filters and selection")
	}
	// Exercise actual catalog controls with synthetic flagged items; no published
	// gear entries are assumed or created by this UI regression test.
	originalMatches := app.matches
	app.matches = []srcapp.Item{
		{ID: 99991, Name: "GM priced test", Kind: "gear", Fields: map[string]interface{}{"GMApprovalRequired": true, "$Cost": "750"}},
		{ID: 99992, Name: "GM unpriced test", Kind: "gear", Fields: map[string]interface{}{"GMApprovalRequired": true, "GMPriceRequired": true}},
	}
	h := app.controls[ID_RESULTS]
	send(h, LB_RESETCONTENT, 0, 0)
	for _, item := range app.matches {
		send(h, LB_ADDSTRING, 0, uintptr(unsafe.Pointer(ptr(item.Name))))
	}
	send(h, 0x0186, 0, 0) // LB_SETCURSEL
	send(hwnd, WM_COMMAND, uintptr(ID_RESULTS|1<<16), 0)
	if !isShown(ID_GM_APPROVAL) || isShown(ID_GM_PRICE) || send(app.controls[ID_GM_APPROVAL], BM_GETCHECK, 0, 0) != 0 {
		t.Fatal("priced approval controls")
	}
	send(app.controls[ID_GM_APPROVAL], 0x00f5, 0, 0)
	send(h, 0x0186, 1, 0)
	send(hwnd, WM_COMMAND, uintptr(ID_RESULTS|1<<16), 0)
	if !isShown(ID_GM_PRICE) || send(app.controls[ID_GM_APPROVAL], BM_GETCHECK, 0, 0) != 0 {
		t.Fatal("approval carried to new selection")
	}
	send(app.controls[ID_GM_APPROVAL], 0x00f5, 0, 0)
	set(app.controls[ID_GM_PRICE], "350")
	before := len(app.char.Gear)
	app.perform(ID_ADD)
	if len(app.char.Gear) != before+1 || !app.char.Gear[before].GMApproved || *app.char.Gear[before].UnitCost != 350 || get(app.controls[ID_GM_PRICE]) != "" || send(app.controls[ID_GM_APPROVAL], BM_GETCHECK, 0, 0) != 0 {
		t.Fatal("approval acquisition or reset failed")
	}
	app.char.Gear = app.char.Gear[:before]
	app.matches = originalMatches
	app.search()
	send(hwnd, WM_COMMAND, ID_SETUP_PAGE, 0)
	if get(app.controls[ID_NAME]) != "Navigation check" || !isShown(ID_NAME) {
		t.Fatal("return to setup")
	}
	set(app.controls[ID_SKILLNAME], "Pistols")
	set(app.controls[ID_SKILLRATING], "3")
	send(hwnd, WM_COMMAND, ID_BROWSE_SKILLS, 0)
	if currentPage != 1 || catalogKind() != "skills" || get(app.controls[ID_SEARCHTEXT]) != "Pistols" || get(app.controls[ID_CATALOG_RATING]) != "3" {
		t.Fatal("Browse skills did not carry the setup search and rating into the catalog")
	}
	openContents()
	if contentsWindow == 0 {
		t.Fatal("record editor")
	}
	defer func() {
		if quoteWindow != 0 {
			procDestroy.Call(quoteWindow)
		}
		if contentsWindow != 0 {
			contentsDirty = false
			procDestroy.Call(contentsWindow)
		}
	}()
	set(contentsFields[10], "Pistols")
	set(contentsFields[11], "3")
	if len(app.char.Skills) != 0 || !strings.Contains(get(contentsLabels[11]), "5 Active points") || !strings.Contains(get(contentsFields[116]), "Active 5 BP after Apply") {
		t.Fatal("unapplied skill did not preview individual cost and pool total")
	}
	send(contentsWindow, WM_COMMAND, 117, 0)
	if get(contentsFields[11]) != "4" || !strings.Contains(get(contentsLabels[11]), "7 Active points") || !strings.Contains(get(contentsFields[116]), "Active 7 BP after Apply") {
		t.Fatal("skill editor increment did not update the pool preview")
	}
	contentsGroup = "Cyberdeck loadout"
	contentsRefresh()
	initial := srcapp.DeckConstruction{ASIST: "hot", Wireless: "radio", WirelessRating: 3, WirelessDeviceCost: 500, ICCM: true, Hardwired: "bod,masking"}
	set(contentsFields[17], initial.String())
	openQuoteEditor(contentsWindow)
	if quoteWindow == 0 {
		t.Fatal("quote editor")
	}
	if !quoteChecked(2) || quoteChoice(8, quoteWireless) != "radio" || get(quoteFields[9]) != "3" {
		t.Fatal("quote was not loaded")
	}
	set(quoteFields[5], "88")
	send(quoteWindow, WM_COMMAND, 100, 0)
	parsed, e := srcapp.ParseDeckConstruction(get(contentsFields[17]))
	if e != nil || parsed == nil || parsed.CableCost != 88 || parsed.WirelessRating != 3 || !parsed.ICCM {
		t.Fatalf("quote roundtrip: %+v %v", parsed, e)
	}
	if app.char.DeckLoadout != nil {
		t.Fatal("quote options prematurely changed character")
	}
	beforeDraft := get(contentsFields[17])
	openQuoteEditor(contentsWindow)
	set(quoteFields[5], "99")
	send(quoteWindow, WM_COMMAND, 102, 0)
	if get(contentsFields[17]) != beforeDraft {
		t.Fatal("cancel modified draft")
	}
	contentsRefresh() // Discard the uncommitted deck draft before switching editors.
	for _, tc := range []struct {
		button int
		kind   string
		group  string
	}{
		{ID_CUSTOM_VEHICLE, "vehicle", "Vehicles"},
		{ID_CUSTOM_WEAPON, "weapon", "Gear"},
	} {
		send(hwnd, WM_COMMAND, uintptr(tc.button), 0)
		style, _, _ := user32.NewProc("GetWindowLongW").Call(contentsFields[109], ^uintptr(15))
		if contentsGroup != tc.group || contentsImportType != tc.kind || style&WS_VISIBLE == 0 || send(contentsFields[109], BM_GETCHECK, 0, 0) != 0 {
			t.Fatalf("%s import control did not open unchecked", tc.kind)
		}
		set(contentsFields[10], "Player-entered "+tc.kind)
		set(contentsFields[15], "SR3 statistics and shop modifications entered by player")
		set(contentsFields[16], "2500")
		if err := contentsApply(); err == nil {
			t.Fatalf("%s accepted without authorization", tc.kind)
		}
		send(contentsFields[109], 0x00f5, 0, 0)
		if err := contentsApply(); err != nil {
			t.Fatalf("%s manual import failed: %v", tc.kind, err)
		}
		list := app.char.Possessions(tc.group)
		p := (*list)[len(*list)-1]
		if p.CustomShopType != tc.kind || !p.CustomShopAuthorized || p.GMApproved || p.UnitCost == nil || *p.UnitCost != 2500 {
			t.Fatalf("%s import not saved: %+v", tc.kind, p)
		}
		*list = (*list)[:len(*list)-1]
	}
	openSkillListEditor()
	if contentsGroup != "Skill list" || contentsWindow == 0 {
		t.Fatal("skill list editor did not open")
	}
	selectContentCombo(114, "Active")
	send(contentsWindow, WM_COMMAND, uintptr(114|CBN_SELCHANGE<<16), 0)
	if contentComboValue(115) != "Choose attribute" {
		t.Fatal("Active skill must require an attribute choice")
	}
	selectContentCombo(114, "Knowledge")
	send(contentsWindow, WM_COMMAND, uintptr(114|CBN_SELCHANGE<<16), 0)
	if contentComboValue(115) != "Intelligence" {
		t.Fatal("Knowledge skill should show Intelligence")
	}
	set(contentsFields[10], "Data Tracking")
	selectContentCombo(114, "Knowledge")
	selectContentCombo(115, "Intelligence")
	set(contentsFields[13], "Investigations")
	if err := contentsApply(); err != nil {
		t.Fatalf("custom skill list apply: %v", err)
	}
	if len(app.catalog.Search("Data Tracking", "Knowledge skills", 10)) != 1 {
		t.Fatal("custom skill not in selected catalog")
	}
	app.char = srcapp.NewCharacter()
	if err := app.quickAddListedSkill("Data Tracking", 2); err != nil || len(app.char.Skills) != 1 || app.char.Skills[0].Link() != "Intelligence" || app.char.Skills[0].Rating != 2 {
		t.Fatalf("quick add custom skill: %+v, %v", app.char.Skills, err)
	}
	list := app.skillList.Clone()
	list.Mode = "replace"
	if err := app.installSkillList(list, true); err != nil {
		t.Fatal(err)
	}
	if len(app.catalog.Search("", "skills", 1000)) != 1 || len(app.catalog.Search("Pistols", "skills", 10)) != 0 {
		t.Fatal("custom list did not replace bundled skills")
	}
	if err := app.quickAddListedSkill("AK:Greater New Orleans", 3); err != nil || len(app.char.Skills) != 2 || app.char.Skills[1].Name != "Area Knowledge: Greater New Orleans" || app.char.Skills[1].Link() != "Intelligence" {
		t.Fatalf("typed area quick add: %+v, %v", app.char.Skills, err)
	}
	if err := app.quickAddListedSkill("Area Knowledge: Greater New Orleans", 3); err == nil {
		t.Fatal("duplicate Area Knowledge was accepted")
	}
	send(hwnd, WM_COMMAND, ID_CATALOG_PAGE, 0)
	send(hwnd, WM_COMMAND, ID_AREA_KNOWLEDGE, 0)
	if contentsGroup != "Skills" || !contentsAreaEntry || contentsWindow == 0 || get(contentsFields[12]) != "Knowledge" || get(contentsFields[14]) != "Intelligence" {
		t.Fatal("Area Knowledge type-in editor did not open")
	}
	set(contentsFields[10], "Bourbon Street")
	set(contentsFields[11], "2")
	if err := contentsApply(); err != nil || len(app.char.Skills) != 3 || app.char.Skills[2].Name != "Area Knowledge: Bourbon Street" || app.char.Skills[2].Class() != "Knowledge" {
		t.Fatalf("Area Knowledge entry: %+v, %v", app.char.Skills, err)
	}
}

func TestEmbeddedVisualStylesManifest(t *testing.T) {
	inst, _, _ := procModule.Call(0)
	res, _, err := kernel32.NewProc("FindResourceW").Call(inst, 1, 24)
	if res == 0 {
		t.Fatal("embedded manifest missing", err)
	}
	size, _, _ := kernel32.NewProc("SizeofResource").Call(inst, res)
	if size < 100 {
		t.Fatal("invalid manifest size", size)
	}
}

func TestEmbeddedAppIcon(t *testing.T) {
	inst, _, _ := procModule.Call(0)
	group, _, err := kernel32.NewProc("FindResourceW").Call(inst, 1, 14) // RT_GROUP_ICON/1.
	if group == 0 {
		t.Fatal("embedded icon group missing", err)
	}
	size, _, _ := kernel32.NewProc("SizeofResource").Call(inst, group)
	if size != 6+7*14 {
		t.Fatal("unexpected icon group size", size)
	}
	for _, pixels := range []uintptr{16, 32} {
		icon, _, err := user32.NewProc("LoadImageW").Call(inst, 1, IMAGE_ICON, pixels, pixels, 0)
		if icon == 0 {
			t.Fatalf("could not load %d-pixel app icon: %v", pixels, err)
		}
		user32.NewProc("DestroyIcon").Call(icon)
	}
}
