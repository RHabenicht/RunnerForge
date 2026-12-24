//go:build windows

package main

import (
	"fmt"
	"nsrcgii/srcapp"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

const (
	WS_OVERLAPPEDWINDOW = 0x00CF0000
	WS_VISIBLE          = 0x10000000
	WS_CHILD            = 0x40000000
	WS_BORDER           = 0x00800000
	WS_VSCROLL          = 0x00200000
	WS_TABSTOP          = 0x00010000
	ES_MULTILINE        = 4
	ES_AUTOVSCROLL      = 0x40
	ES_READONLY         = 0x800
	ES_AUTOHSCROLL      = 0x80
	BS_PUSHBUTTON       = 0
	BS_AUTOCHECKBOX     = 3
	BM_GETCHECK         = 0x00f0
	BM_SETCHECK         = 0x00f1
	BST_CHECKED         = 1
	CBS_DROPDOWNLIST    = 3
	LBS_NOTIFY          = 1
	WS_EX_CLIENTEDGE    = 0x200
	WM_CREATE           = 0x0001
	WM_DESTROY          = 0x0002
	WM_COMMAND          = 0x0111
	WM_CLOSE            = 0x0010
	WM_SETFONT          = 0x0030
	MB_OK               = 0
	MB_ICONWARNING      = 0x30
	MB_YESNOCANCEL      = 3
	IDYES               = 6
	IDCANCEL            = 2
	CB_ADDSTRING        = 0x0143
	CB_RESETCONTENT     = 0x014B
	CB_SETCURSEL        = 0x014E
	CB_GETCURSEL        = 0x0147
	CB_GETLBTEXT        = 0x0148
	CB_FINDSTRINGEXACT  = 0x0158
	LB_ADDSTRING        = 0x0180
	LB_RESETCONTENT     = 0x0184
	LB_GETCURSEL        = 0x0188
	LB_ERR              = 0xFFFFFFFF
	SW_SHOW             = 5
	IMAGE_ICON          = 1
	LR_SHARED           = 0x8000
	SM_CXICON           = 11
	SM_CYICON           = 12
	SM_CXSMICON         = 49
	SM_CYSMICON         = 50
	CS_HREDRAW          = 2
	CS_VREDRAW          = 1
	CW_USEDEFAULT       = 0x80000000
	EN_CHANGE           = 0x0300
	CBN_SELCHANGE       = 1
)

var (
	user32        = syscall.NewLazyDLL("user32.dll")
	kernel32      = syscall.NewLazyDLL("kernel32.dll")
	gdi32         = syscall.NewLazyDLL("gdi32.dll")
	comdlg32      = syscall.NewLazyDLL("comdlg32.dll")
	procReg       = user32.NewProc("RegisterClassExW")
	procCreate    = user32.NewProc("CreateWindowExW")
	procDef       = user32.NewProc("DefWindowProcW")
	procMessage   = user32.NewProc("MessageBoxW")
	procSend      = user32.NewProc("SendMessageW")
	procSet       = user32.NewProc("SetWindowTextW")
	procGet       = user32.NewProc("GetWindowTextW")
	procGetLen    = user32.NewProc("GetWindowTextLengthW")
	procGetMsg    = user32.NewProc("GetMessageW")
	procTranslate = user32.NewProc("TranslateMessage")
	procDispatch  = user32.NewProc("DispatchMessageW")
	procQuit      = user32.NewProc("PostQuitMessage")
	procDestroy   = user32.NewProc("DestroyWindow")
	procShow      = user32.NewProc("ShowWindow")
	procUpdate    = user32.NewProc("UpdateWindow")
	procModule    = kernel32.NewProc("GetModuleHandleW")
	procStock     = gdi32.NewProc("GetStockObject")
	title         = "RunnerForge 0.2.51 — Shadowrun Third Edition"
	window        uintptr
	app           *application
)

type point struct{ X, Y int32 }
type msg struct {
	Hwnd    uintptr
	Message uint32
	Pad     uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
	Private uint32
}
type wndclassex struct {
	CbSize     uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}
type ofn struct {
	Size            uint32
	Owner           uintptr
	Instance        uintptr
	Filter          *uint16
	CustomFilter    *uint16
	MaxCustomFilter uint32
	FilterIndex     uint32
	File            *uint16
	MaxFile         uint32
	FileTitle       *uint16
	MaxFileTitle    uint32
	InitialDir      *uint16
	Title           *uint16
	Flags           uint32
	FileOffset      uint16
	FileExtension   uint16
	DefExt          *uint16
	CustData        uintptr
	Hook            uintptr
	TemplateName    *uint16
	Reserved        uintptr
	Reserved2       uint32
	FlagsEx         uint32
}
type application struct {
	char        *srcapp.Character
	baseCatalog *srcapp.Catalogue
	catalog     *srcapp.Catalogue
	skillList   srcapp.SkillList
	controls    map[int]uintptr
	matches     []srcapp.Item
	dirty       bool
	savePath    string
	loading     bool
}

func ptr(s string) *uint16 { return syscall.StringToUTF16Ptr(s) }
func send(hwnd uintptr, m uint32, w, l uintptr) uintptr {
	r, _, _ := procSend.Call(hwnd, uintptr(m), w, l)
	return r
}

// Win32 returns -1 for an empty list or combo selection. On 64-bit Windows
// syscall.Proc.Call sign-extends that value, so compare its low 32 bits.
func invalidSelection(index uintptr) bool { return uint32(index) == LB_ERR }
func set(hwnd uintptr, s string)          { procSet.Call(hwnd, uintptr(unsafe.Pointer(ptr(s)))) }
func get(hwnd uintptr) string {
	if hwnd == 0 {
		return ""
	}
	n, _, _ := procGetLen.Call(hwnd)
	b := make([]uint16, n+2)
	procGet.Call(hwnd, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	return syscall.UTF16ToString(b)
}
func msgbox(s string, flags uintptr) int {
	v, _, _ := procMessage.Call(window, uintptr(unsafe.Pointer(ptr(s))), uintptr(unsafe.Pointer(ptr(title))), flags)
	return int(v)
}
func ctl(class, label string, style uint32, x, y, w, h, id int) uintptr {
	ex, style := modernControlStyle(class, style)
	v, _, _ := procCreate.Call(ex, uintptr(unsafe.Pointer(ptr(class))), uintptr(unsafe.Pointer(ptr(label))), uintptr(style|WS_CHILD|WS_VISIBLE), uintptr(x), uintptr(y), uintptr(w), uintptr(h), window, uintptr(id), 0, 0)
	setUIFont(v, 0)
	styleInput(v, class)
	if id > 0 {
		app.controls[id] = v
	}
	return v
}
func text(label string, x, y, w, h int) { ctl("STATIC", label, 0, x, y, w, h, 0) }
func edit(value string, x, y, w, h, id int, multiline bool) uintptr {
	style := uint32(WS_BORDER | ES_AUTOHSCROLL | WS_TABSTOP)
	if multiline {
		style = WS_BORDER | WS_VSCROLL | ES_MULTILINE | ES_AUTOVSCROLL
	}
	return ctl("EDIT", value, style, x, y, w, h, id)
}
func button(label string, x, y, w, h, id int) {
	ctl("BUTTON", label, BS_PUSHBUTTON|WS_TABSTOP, x, y, w, h, id)
}
func combo(values []string, x, y, w, h, id int, selected string) {
	c := ctl("COMBOBOX", "", CBS_DROPDOWNLIST|WS_VSCROLL|WS_TABSTOP, x, y, w, h, id)
	for i, v := range values {
		send(c, CB_ADDSTRING, 0, uintptr(unsafe.Pointer(ptr(v))))
		if v == selected {
			send(c, CB_SETCURSEL, uintptr(i), 0)
		}
	}
}
func comboVal(id int) string {
	h := app.controls[id]
	i := send(h, CB_GETCURSEL, 0, 0)
	if invalidSelection(i) {
		return ""
	}
	s := make([]uint16, 256)
	send(h, CB_GETLBTEXT, i, uintptr(unsafe.Pointer(&s[0])))
	return syscall.UTF16ToString(s)
}

var creationMethods = []string{"Priority", "Build Points"}
var buildMagicOptions = []string{"Mundane", "Full Magician", "Aspected Magician", "Adept"}
var buildResourceOptions = []string{"500", "5000", "20000", "90000", "200000", "400000", "650000", "1000000"}
var catalogCategories = []struct{ label, kind string }{
	{"All categories", "all"}, {"Gear", "gear"}, {"Cyberware", "cyberware"},
	{"Bioware", "bioware"}, {"Adept powers", "adept_powers"},
	{"All skills", "skills"}, {"Active skills", "Active skills"},
	{"Knowledge skills", "Knowledge skills"}, {"Language skills", "Language skills"},
	{"Spells", "spells"}, {"Vehicles", "vehicles"}, {"Cyberdecks", "cyberdecks"},
	{"Edges and flaws", "edges_flaws"}, {"Totems", "totems"},
	{"Magic gear", "magic_gear"}, {"Contacts", "contacts"}, {"Lifestyles", "lifestyles"},
}

func catalogCategoryLabels() []string {
	labels := make([]string, 0, len(catalogCategories))
	for _, category := range catalogCategories {
		labels = append(labels, category.label)
	}
	return labels
}
func catalogKind() string {
	label := comboVal(ID_KIND)
	for _, category := range catalogCategories {
		if category.label == label {
			return category.kind
		}
	}
	return "all"
}
func selectCatalogKind(kind string) {
	for _, category := range catalogCategories {
		if category.kind == kind {
			selectCombo(ID_KIND, category.label)
			return
		}
	}
}

func selectCombo(id int, selected string) {
	h := app.controls[id]
	if h == 0 {
		return
	}
	index := send(h, CB_FINDSTRINGEXACT, ^uintptr(0), uintptr(unsafe.Pointer(ptr(selected))))
	if int32(index) != -1 {
		send(h, CB_SETCURSEL, index, 0)
	}
}

func pickFile(save bool, filter string, def string) string {
	buf := make([]uint16, 1024)
	f := append(utf16.Encode([]rune(filter)), 0)
	var o ofn
	o.Size = uint32(unsafe.Sizeof(o))
	o.Owner = window
	if contentsWindow != 0 {
		o.Owner = contentsWindow
	}
	if raceWindow != 0 {
		o.Owner = raceWindow
	}
	o.File = &buf[0]
	o.MaxFile = uint32(len(buf))
	o.Filter = &f[0]
	o.Flags = 0x00080000 | 0x00000004 | 0x00000800
	if save {
		o.Flags |= 0x00000002
	} else {
		o.Flags |= 0x00001000
	}
	if def != "" {
		o.DefExt = ptr(def)
	}
	target := "GetOpenFileNameW"
	if save {
		target = "GetSaveFileNameW"
	}
	ret, _, _ := comdlg32.NewProc(target).Call(uintptr(unsafe.Pointer(&o)))
	runtime.KeepAlive(f)
	if ret == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

var attrs = []string{"Body", "Quickness", "Strength", "Charisma", "Intelligence", "Willpower"}
var pri = []string{"Resources", "Attributes", "Race", "Skills", "Magic"}

func setupUI() {
	initUIStyle()
	currentPage = 0
	label := func(id int, value string, level int) {
		h := ctl("STATIC", value, 0, 0, 0, 1, 1, id)
		setUIFont(h, level)
	}
	label(ID_BRAND, "RunnerForge", 2)
	label(ID_SUBTITLE, "Shadowrun Third Edition", 0)
	label(ID_PAGE_TITLE, "Character setup", 1)
	label(ID_SUMMARY_TITLE, "Character overview", 1)
	label(ID_FUNDS_LABEL, "Resources remaining", 0)
	label(ID_FUNDS_VALUE, "", 3)
	label(ID_ESSENCE_LABEL, "Essence", 0)
	label(ID_ESSENCE_VALUE, "", 3)
	label(ID_STATUS, "Ready  |  SR3 rules and source-checked catalog", 0)
	for i, id := range []int{ID_NEW, ID_OPEN, ID_SAVE, ID_IMPORT, ID_HTML, ID_PDF, ID_SETUP_PAGE, ID_CATALOG_PAGE, ID_REMOVE} {
		button([]string{"New", "Open…", "Save", "Import .sr3…", "Export HTML…", "Export PDF…", "Character setup", "Browse catalog", "Edit character…"}[i], 0, 0, 1, 1, id)
	}
	label(ID_NAME_LABEL, "Character name", 0)
	edit("", 0, 0, 1, 1, ID_NAME, false)
	label(ID_RACE_LABEL, "Metatype", 0)
	combo(nil, 0, 0, 1, 1, ID_RACE, "")
	label(ID_METHOD_LABEL, "Creation method", 0)
	combo(creationMethods, 0, 0, 1, 1, ID_METHOD, "Priority")
	label(ID_BUDGET_LABEL, "BP budget", 0)
	edit("120", 0, 0, 1, 1, ID_BP_BUDGET, false)
	label(ID_MAGIC_LABEL, "Magic", 0)
	combo(buildMagicOptions, 0, 0, 1, 1, ID_BP_MAGIC, "Mundane")
	label(ID_RESOURCES_LABEL, "Resources (¥)", 0)
	combo(buildResourceOptions, 0, 0, 1, 1, ID_BP_RESOURCES, "5000")
	for i, k := range pri {
		label(ID_PRIORITY_LABEL+i, k, 0)
		combo([]string{"A", "B", "C", "D", "E"}, 0, 0, 1, 1, ID_PRIORITY+i, app.char.Priority[k])
	}
	label(ID_ATTR_TITLE, "Base attributes", 1)
	for i, k := range attrs {
		label(ID_ATTR_LABEL+i, k, 0)
		edit(strconv.Itoa(app.char.Attributes[k]), 0, 0, 1, 1, ID_ATTR+i, false)
		button("▲", 0, 0, 1, 1, ID_ATTR_UP+i)
		button("▼", 0, 0, 1, 1, ID_ATTR_DOWN+i)
		label(ID_ATTR_COST+i, "", 0)
	}
	label(ID_SKILL_LABEL, "Skill name (exact)", 0)
	edit("", 0, 0, 1, 1, ID_SKILLNAME, false)
	label(ID_SKILL_RATING_LABEL, "Rating", 0)
	edit("1", 0, 0, 1, 1, ID_SKILLRATING, false)
	button("▲", 0, 0, 1, 1, ID_SKILLRATING_UP)
	button("▼", 0, 0, 1, 1, ID_SKILLRATING_DOWN)
	label(ID_SKILL_COST, "Cost: —", 0)
	button("Add skill", 0, 0, 1, 1, ID_SKILL)
	button("Browse skills…", 0, 0, 1, 1, ID_BROWSE_SKILLS)
	button("Validate", 0, 0, 1, 1, ID_CALC)
	button("Edit race…", 0, 0, 1, 1, ID_EDIT_RACE)
	button("Load race…", 0, 0, 1, 1, ID_CUSTOM_RACE)
	button("Skill lists…", 0, 0, 1, 1, ID_SKILL_LIST)
	label(ID_OPTIONAL_RULES_LABEL, "Traits and optional rules", 1)
	ctl("BUTTON", "Stress Rules (Man & Machine)", BS_AUTOCHECKBOX|WS_TABSTOP, 0, 0, 1, 1, ID_STRESS_RULES)
	ctl("BUTTON", "Albino (Companion)", BS_AUTOCHECKBOX|WS_TABSTOP, 0, 0, 1, 1, ID_ALBINO)
	label(ID_ALBINO_FLAW_LABEL, "Required Flaw", 0)
	combo(append([]string{"Choose a Flaw"}, srcapp.AlbinoFlaws...), 0, 0, 1, 1, ID_ALBINO_FLAW, "Choose a Flaw")
	label(ID_SEARCH_LABEL, "Find by name, category or source", 0)
	edit("", 0, 0, 1, 1, ID_SEARCHTEXT, false)
	label(ID_CATEGORY_LABEL, "Category", 0)
	combo(catalogCategoryLabels(), 0, 0, 1, 1, ID_KIND, "All categories")
	button("Clear", 0, 0, 1, 1, ID_SEARCH)
	label(ID_RESULT_LABEL, "Catalog results", 0)
	label(ID_OVERVIEW_LABEL, "Character overview", 1)
	results := ctl("LISTBOX", "", catalogListStyle(), 0, 0, 1, 1, ID_RESULTS)
	if drawThemeEnabled {
		send(results, 0x01a0, 0, 44)
	} // LB_SETITEMHEIGHT
	ctl("EDIT", "Select a result to see its stats and source.", WS_BORDER|WS_VSCROLL|WS_TABSTOP|ES_MULTILINE|ES_AUTOVSCROLL|ES_READONLY, 0, 0, 1, 1, ID_ITEM_DETAILS)
	ctl("BUTTON", "GM Approval", BS_AUTOCHECKBOX|WS_TABSTOP, 0, 0, 1, 1, ID_GM_APPROVAL)
	label(ID_GM_PRICE_LABEL, "GM price (¥)", 0)
	edit("", 0, 0, 1, 1, ID_GM_PRICE, false)
	label(ID_CATALOG_RATING_LABEL, "Skill rating", 0)
	edit("1", 0, 0, 1, 1, ID_CATALOG_RATING, false)
	button("▲", 0, 0, 1, 1, ID_CATALOG_RATING_UP)
	button("▼", 0, 0, 1, 1, ID_CATALOG_RATING_DOWN)
	label(ID_CATALOG_COST, "", 0)
	label(ID_SPEND_LINE, "", 0)
	label(ID_RESOURCE_LINE, "", 0)
	button("Add selected item", 0, 0, 1, 1, ID_ADD)
	button("Area Knowledge…", 0, 0, 1, 1, ID_AREA_KNOWLEDGE)
	button("Enter custom weapon…", 0, 0, 1, 1, ID_CUSTOM_WEAPON)
	button("Enter custom vehicle…", 0, 0, 1, 1, ID_CUSTOM_VEHICLE)
	button("Design firearm (CC)…", 0, 0, 1, 1, ID_DESIGN_WEAPON)
	button("Design vehicle (R3R)…", 0, 0, 1, 1, ID_DESIGN_VEHICLE)
	ctl("EDIT", "", WS_BORDER|WS_VSCROLL|WS_TABSTOP|ES_MULTILINE|ES_AUTOVSCROLL|ES_READONLY, 0, 0, 1, 1, ID_SUMMARY)
	app.search()
	app.populate()
	layoutCurrentWindow()
	refreshMainPage()
}
func (a *application) populate() {
	a.loading = true
	a.resetGMApproval()
	defer func() { a.loading = false; a.dirty = false; refreshMainPage(); a.updateOverview(); a.updateStatus() }()
	set(a.controls[ID_NAME], a.char.Name)
	checked := uintptr(0)
	if a.char.StressRules {
		checked = BST_CHECKED
	}
	send(a.controls[ID_STRESS_RULES], BM_SETCHECK, checked, 0)
	checked = 0
	if a.char.Albino {
		checked = BST_CHECKED
	}
	send(a.controls[ID_ALBINO], BM_SETCHECK, checked, 0)
	flaw := a.char.AlbinoFlaw
	if flaw == "" {
		flaw = "Choose a Flaw"
	}
	selectCombo(ID_ALBINO_FLAW, flaw)
	a.populateRaces()
	method := "Priority"
	allocation := srcapp.BuildPointAllocation{Budget: 120, Resources: 5000, Magic: a.char.MagicChoice()}
	if a.char.BuildPoints != nil {
		method = "Build Points"
		allocation = *a.char.BuildPoints
	}
	selectCombo(ID_METHOD, method)
	set(a.controls[ID_BP_BUDGET], strconv.Itoa(allocation.Budget))
	selectCombo(ID_BP_MAGIC, allocation.Magic)
	selectCombo(ID_BP_RESOURCES, strconv.Itoa(allocation.Resources))
	for i, k := range pri {
		selectCombo(ID_PRIORITY+i, a.char.Priority[k])
	}
	for i, k := range attrs {
		set(a.controls[ID_ATTR+i], strconv.Itoa(a.char.Attributes[k]))
	}
	a.updateOverview()
}

var loadedRaces []srcapp.RaceDefinition

func (a *application) populateRaces() {
	control := a.controls[ID_RACE]
	send(control, CB_RESETCONTENT, 0, 0)
	names := srcapp.RaceNames()
	if a.char.Shapeshifter != nil {
		names = append(names, a.char.Shapeshifter.Species+" shapeshifter")
	}
	for _, r := range loadedRaces {
		names = append(names, r.Name)
	}
	if a.char.CustomRace != nil {
		found := false
		for _, name := range names {
			if name == a.char.CustomRace.Name {
				found = true
			}
		}
		if !found {
			names = append(names, a.char.CustomRace.Name)
		}
	}
	for _, name := range names {
		index := send(control, CB_ADDSTRING, 0, uintptr(unsafe.Pointer(ptr(name))))
		if name == a.char.Race {
			send(control, CB_SETCURSEL, index, 0)
		}
	}
}

func (a *application) sync() {
	a.char.Name = get(a.controls[ID_NAME])
	if h := a.controls[ID_STRESS_RULES]; h != 0 {
		a.char.StressRules = send(h, BM_GETCHECK, 0, 0) == BST_CHECKED
	}
	a.char.Albino = send(a.controls[ID_ALBINO], BM_GETCHECK, 0, 0) == BST_CHECKED
	a.char.AlbinoFlaw = ""
	if a.char.Albino && comboVal(ID_ALBINO_FLAW) != "Choose a Flaw" {
		a.char.AlbinoFlaw = comboVal(ID_ALBINO_FLAW)
	}
	a.char.MagicType = comboVal(ID_BP_MAGIC)
	if race := comboVal(ID_RACE); race != "" {
		if race != a.char.Race {
			for _, r := range loadedRaces {
				if r.Name == race {
					if err := a.char.SelectPackRace(r); err != nil {
						msgbox(err.Error(), MB_ICONWARNING)
						a.populateRaces()
						return
					}
					break
				}
			}
		}
		a.char.Race = race
	}
	if comboVal(ID_METHOD) == "Build Points" {
		budget, _ := strconv.Atoi(strings.TrimSpace(get(a.controls[ID_BP_BUDGET])))
		resources, _ := strconv.Atoi(comboVal(ID_BP_RESOURCES))
		a.char.BuildPoints = &srcapp.BuildPointAllocation{
			Budget: budget, Resources: resources, Magic: comboVal(ID_BP_MAGIC), ExtraKnowledge: extraKnowledge(a.char),
		}
	} else {
		a.char.BuildPoints = nil
	}
	for i, k := range pri {
		a.char.Priority[k] = comboVal(ID_PRIORITY + i)
	}
	for i, k := range attrs {
		n, e := strconv.Atoi(strings.TrimSpace(get(a.controls[ID_ATTR+i])))
		if e != nil {
			n = 0
		}
		a.char.Attributes[k] = n
	}
}
func (a *application) update() {
	a.sync()
	a.updateOverview()
	refreshMainPage()
	a.updateStatus()
}
func (a *application) updateOverview() {
	ch := a.char
	valid := true
	if currentPage == 0 && !a.loading {
		ch, valid = a.creationPreview()
	}
	if valid {
		set(a.controls[ID_SUMMARY], ch.Summary())
	} else {
		set(a.controls[ID_SUMMARY], "Finish the numeric entry to update the overview.\r\n\r\n"+a.char.Summary())
	}
	set(a.controls[ID_FUNDS_VALUE], fmt.Sprintf("¥%d", ch.ResourceBudget()-ch.ResourceAllocation().Spent))
	set(a.controls[ID_ESSENCE_VALUE], fmt.Sprintf("%.2f", ch.Essence()))
	a.refreshSpendPreview(ch, valid)
}

// Creation controls are a draft until Save, Validate, or another explicit
// action applies them. Copy the maps so a live preview cannot alter the save.
func (a *application) creationPreview() (*srcapp.Character, bool) {
	ch := *a.char
	ch.Attributes = make(map[string]int, len(a.char.Attributes))
	for k, v := range a.char.Attributes {
		ch.Attributes[k] = v
	}
	ch.Priority = make(map[string]string, len(a.char.Priority))
	for k, v := range a.char.Priority {
		ch.Priority[k] = v
	}
	ch.Name = get(a.controls[ID_NAME])
	ch.Albino = send(a.controls[ID_ALBINO], BM_GETCHECK, 0, 0) == BST_CHECKED
	ch.AlbinoFlaw = ""
	if ch.Albino && comboVal(ID_ALBINO_FLAW) != "Choose a Flaw" {
		ch.AlbinoFlaw = comboVal(ID_ALBINO_FLAW)
	}
	ch.MagicType = comboVal(ID_BP_MAGIC)
	if race := comboVal(ID_RACE); race != "" {
		ch.Race = race
	}
	valid := true
	if comboVal(ID_METHOD) == "Build Points" {
		budget, err := strconv.Atoi(strings.TrimSpace(get(a.controls[ID_BP_BUDGET])))
		if err != nil || budget < 1 {
			valid = false
		}
		resources, _ := strconv.Atoi(comboVal(ID_BP_RESOURCES))
		ch.BuildPoints = &srcapp.BuildPointAllocation{Budget: budget, Resources: resources, Magic: ch.MagicType, ExtraKnowledge: extraKnowledge(a.char)}
	} else {
		ch.BuildPoints = nil
	}
	for i, k := range pri {
		ch.Priority[k] = comboVal(ID_PRIORITY + i)
	}
	for i, k := range attrs {
		n, err := strconv.Atoi(strings.TrimSpace(get(a.controls[ID_ATTR+i])))
		if err != nil || n < 1 || n > 6 {
			valid = false
			set(a.controls[ID_ATTR_COST+i], "—")
			continue
		}
		ch.Attributes[k] = n
		if ch.BuildPoints == nil {
			set(a.controls[ID_ATTR_COST+i], fmt.Sprintf("%d pts", n))
		} else {
			set(a.controls[ID_ATTR_COST+i], fmt.Sprintf("%d BP", n*2))
		}
	}
	if valid {
		// Preserve the base labels and editable purchased ratings. The cost
		// row is wide enough for a short current-rating indicator.
		hasAdeptIncrease := false
		for i, k := range attrs {
			if ch.AdeptPhysicalAttributeBonus(k) > 0 {
				value := get(a.controls[ID_ATTR_COST+i])
				set(a.controls[ID_ATTR_COST+i], fmt.Sprintf("%s | %d", value, ch.CurrentAttribute(k)))
				hasAdeptIncrease = true
			}
		}
		heading := "Base attributes"
		if hasAdeptIncrease {
			heading += " (cost | current)"
		}
		set(a.controls[ID_ATTR_TITLE], heading)
	}
	return &ch, valid
}

func (a *application) refreshSpendPreview(ch *srcapp.Character, valid bool) {
	if !valid {
		set(a.controls[ID_SPEND_LINE], "Finish the numeric entry for current totals")
		set(a.controls[ID_RESOURCE_LINE], "")
	} else {
		if ch.BuildPoints != nil {
			set(a.controls[ID_SPEND_LINE], fmt.Sprintf("Attr %d BP  •  Skills %d BP  •  Total %d/%d BP", 2*ch.AttributeSpent(), ch.SkillSpent(), ch.BuildPointSpent(), ch.BuildPoints.Budget))
		} else {
			set(a.controls[ID_SPEND_LINE], fmt.Sprintf("Attributes %d / %d  •  Skills %d / %d", ch.AttributeSpent(), ch.AttributeBudget(), ch.SkillSpent(), ch.SkillBudget()))
		}
		spent := ch.ResourceAllocation().Spent
		set(a.controls[ID_RESOURCE_LINE], fmt.Sprintf("Resources ¥%d spent / ¥%d  •  ¥%d left", spent, ch.ResourceBudget(), ch.ResourceBudget()-spent))
	}
	a.refreshQuickSkillCost(ch)
	a.refreshCatalogSkillCost(ch)
}

func (a *application) refreshQuickSkillCost(ch *srcapp.Character) {
	name := strings.TrimSpace(get(a.controls[ID_SKILLNAME]))
	rating, err := strconv.Atoi(strings.TrimSpace(get(a.controls[ID_SKILLRATING])))
	label := "Cost: —"
	if name != "" && err == nil && rating >= 1 && rating <= 6 {
		var skill *srcapp.Rated
		if area, typed := srcapp.AreaKnowledgePlace(name); typed {
			if candidate, e := srcapp.NewAreaKnowledgeSkill(area, rating); e == nil {
				skill = &candidate
			}
		} else {
			for _, item := range a.catalog.SearchPlayer(name, "skills", 6000) {
				if strings.EqualFold(item.Name, name) {
					if skill != nil {
						skill = nil // Ambiguous name; choose in the catalog.
						break
					}
					linked, _ := item.Fields["linked_attribute"].(string)
					candidate := srcapp.Rated{Name: item.Name, Category: item.Category, LinkedAttribute: linked, Rating: rating}
					skill = &candidate
				}
			}
		}
		if skill != nil {
			if cost, ok := ch.SkillPointCost(*skill); ok {
				label = fmt.Sprintf("Cost: %d pts", cost)
			}
		}
	}
	set(a.controls[ID_SKILL_COST], label)
}

func (a *application) refreshCatalogSkillCost(ch *srcapp.Character) {
	label := ""
	if item, selected := a.selectedCatalogItem(); selected && item.Kind == "skills" {
		rating, err := strconv.Atoi(strings.TrimSpace(get(a.controls[ID_CATALOG_RATING])))
		if err == nil && rating >= 1 && rating <= 6 {
			linked, _ := item.Fields["linked_attribute"].(string)
			if cost, ok := ch.SkillPointCost(srcapp.Rated{Name: item.Name, Category: item.Category, LinkedAttribute: linked, Rating: rating}); ok {
				label = fmt.Sprintf("Cost: %d %s pts", cost, srcapp.Rated{Name: item.Name, Category: item.Category}.Class())
			}
		}
	}
	set(a.controls[ID_CATALOG_COST], label)
}

func stepRating(hwnd uintptr, delta, minimum, maximum int) bool {
	previous := get(hwnd)
	value, err := strconv.Atoi(strings.TrimSpace(previous))
	if err != nil {
		value = minimum
	} else {
		value = max(minimum, min(maximum, value+delta))
	}
	next := strconv.Itoa(value)
	if next == previous {
		return false
	}
	set(hwnd, next)
	return true
}
func (a *application) updateStatus() {
	status := "Ready"
	if a.dirty {
		status = "Unsaved changes"
	}
	if a.savePath != "" {
		status += "  |  " + filepath.Base(a.savePath)
	}
	set(a.controls[ID_STATUS], status+"  |  SR3 character workspace")
}
func (a *application) search() {
	q := get(a.controls[ID_SEARCHTEXT])
	kind := catalogKind()
	limit := 400
	if kind == "skills" || strings.HasSuffix(kind, " skills") {
		limit = 6000
	}
	a.matches = a.catalog.SearchPlayer(q, kind, limit+1)
	truncated := len(a.matches) > limit
	if truncated {
		a.matches = a.matches[:limit]
	}
	h := a.controls[ID_RESULTS]
	send(h, LB_RESETCONTENT, 0, 0)
	label := fmt.Sprintf("%d matches", len(a.matches))
	if truncated {
		label = fmt.Sprintf("First %d matches — narrow the search", limit)
	}
	set(a.controls[ID_RESULT_LABEL], label)
	a.resetGMApproval()
	longest := 0
	for _, v := range a.matches {
		s := fmt.Sprintf("%s  [%s]  (%s)", v.Name, v.Kind, strings.Join(v.Sources, ","))
		if v.RequiresGMApproval() {
			s += " [GM Approval]"
		}
		send(h, LB_ADDSTRING, 0, uintptr(unsafe.Pointer(ptr(s))))
		longest = max(longest, len([]rune(s)))
	}
	send(h, 0x0194, uintptr(longest*9+20), 0) // horizontal extent
	a.refreshCatalogSelection()
}

func (a *application) selectedCatalogItem() (*srcapp.Item, bool) {
	index := send(a.controls[ID_RESULTS], LB_GETCURSEL, 0, 0)
	if invalidSelection(index) || index >= uintptr(len(a.matches)) {
		return nil, false
	}
	return &a.matches[index], true
}

func (a *application) refreshCatalogSelection() {
	if a.controls[ID_ITEM_DETAILS] == 0 {
		return
	}
	item, selected := a.selectedCatalogItem()
	skill := selected && item.Kind == "skills"
	mainVisible(ID_CATALOG_RATING_LABEL, currentPage == 1 && skill)
	mainVisible(ID_CATALOG_RATING, currentPage == 1 && skill)
	mainVisible(ID_CATALOG_RATING_UP, currentPage == 1 && skill)
	mainVisible(ID_CATALOG_RATING_DOWN, currentPage == 1 && skill)
	mainVisible(ID_CATALOG_COST, currentPage == 1 && skill)
	user32.NewProc("EnableWindow").Call(a.controls[ID_ADD], boolToUintptr(selected))
	if !selected {
		set(a.controls[ID_ITEM_DETAILS], "Select a result to see its stats and source.\r\n\r\nType in the search box to filter the list. Choose a category to narrow it further.")
		set(a.controls[ID_ADD], "Select an item to add")
	} else {
		linked := ""
		if skill {
			value, _ := item.Fields["linked_attribute"].(string)
			linked = a.char.SkillLinkDisplay(srcapp.Rated{Name: item.Name, Category: item.Category, LinkedAttribute: value})
			set(a.controls[ID_ADD], "Add selected skill")
		} else {
			set(a.controls[ID_ADD], "Add selected item")
		}
		set(a.controls[ID_ITEM_DETAILS], catalogItemDetails(*item, a.catalog.Books, linked))
	}
	a.refreshGMApproval()
	a.refreshCatalogSkillCost(a.char)
}

func boolToUintptr(value bool) uintptr {
	if value {
		return 1
	}
	return 0
}

func (a *application) installSkillList(list srcapp.SkillList, save bool) error {
	validated, err := list.Validated()
	if err != nil {
		return err
	}
	catalog, err := a.baseCatalog.WithSkillList(validated)
	if err != nil {
		return err
	}
	if save {
		if err := srcapp.SaveStoredSkillList(validated); err != nil {
			return err
		}
	}
	a.skillList = validated
	a.catalog = catalog
	if a.controls[ID_SEARCHTEXT] != 0 {
		a.search()
	}
	return nil
}

func (a *application) quickAddListedSkill(name string, rating int) error {
	if a.char.Career {
		return fmt.Errorf("learn skills in Manage records so karma is charged")
	}
	if name == "" || rating < 1 || rating > 6 {
		return fmt.Errorf("enter a listed skill name and rating from 1 to 6")
	}
	if area, typed := srcapp.AreaKnowledgePlace(name); typed {
		skill, err := srcapp.NewAreaKnowledgeSkill(area, rating)
		if err != nil {
			return err
		}
		for _, current := range a.char.Skills {
			if place, ok := srcapp.AreaKnowledgePlace(current.Name); ok && strings.EqualFold(place, area) {
				return fmt.Errorf("Area Knowledge for %s is already on this character", area)
			}
		}
		a.char.Skills = append(a.char.Skills, skill)
		return nil
	}
	var chosen *srcapp.Item
	for _, item := range a.catalog.SearchPlayer(name, "skills", 6000) {
		if strings.EqualFold(item.Name, name) {
			if chosen != nil {
				return fmt.Errorf("more than one skill has that name; choose one in the catalog")
			}
			copy := item
			chosen = &copy
		}
	}
	if chosen == nil {
		return fmt.Errorf("skill is not in the active list; browse skills or add it with Skill lists…")
	}
	return a.addCatalogSkill(*chosen, rating)
}

func (a *application) addCatalogSkill(item srcapp.Item, rating int) error {
	if a.char.Career {
		return fmt.Errorf("learn skills in Edit character so karma is charged")
	}
	if item.Kind != "skills" || rating < 1 || rating > 6 {
		return fmt.Errorf("choose a skill rating from 1 to 6")
	}
	if item.RequiresGMApproval() {
		return fmt.Errorf("this skill requires GM approval; add an approved definition in Skill lists…")
	}
	for _, skill := range a.char.Skills {
		if strings.EqualFold(skill.Name, item.Name) {
			return fmt.Errorf("skill already on this character; edit it in Edit character")
		}
	}
	if err := a.char.AddPlayerItem(item); err != nil {
		return err
	}
	a.char.Skills[len(a.char.Skills)-1].Rating = rating
	return nil
}
func (a *application) beforeReplace() bool {
	if !a.dirty {
		return true
	}
	switch msgbox("Unsaved changes will be lost. Continue?", MB_YESNOCANCEL|MB_ICONWARNING) {
	case IDYES:
		return true
	default:
		return false
	}
}
func (a *application) perform(id int) {
	switch id {
	case ID_NEW:
		if !a.beforeReplace() {
			return
		}
		a.char = srcapp.NewCharacter()
		a.savePath = ""
		a.populate()
	case ID_EDIT_RACE:
		openRaceEditor()
	case ID_CUSTOM_RACE:
		path := pickFile(false, "Race files (*.dat;*.json)\x00*.dat;*.json\x00\x00", "")
		if path == "" {
			return
		}
		if pack, err := srcapp.LoadRacePack(path); err == nil {
			a.sync()
			loadedRaces = pack.Races
			a.populateRaces()
			msgbox("Loaded "+pack.Name+". Select a custom race from the Race list. Default races are unchanged.", MB_OK)
			return
		}
		race, err := srcapp.LoadRaceDefinition(path)
		if err != nil {
			msgbox("Could not load race file: "+err.Error(), MB_OK|MB_ICONWARNING)
			return
		}
		a.sync()
		if err := a.char.SelectPackRace(*race); err != nil {
			msgbox(err.Error(), MB_ICONWARNING)
			return
		}
		a.populateRaces()
		if race.Priority == "" {
			selectCombo(ID_METHOD, "Build Points")
		}
		a.dirty = true
		a.update()
	case ID_CALC:
		a.update()
		issues := a.char.Validate()
		if len(issues) == 0 {
			msgbox("No issues found by the current creation checks.", MB_OK)
		} else {
			shown := issues
			if len(shown) > 10 {
				shown = shown[:10]
			}
			message := "Review these character entries:\r\n\r\n• " + strings.Join(shown, "\r\n• ")
			if len(issues) > len(shown) {
				message += fmt.Sprintf("\r\n\r\n%d more findings appear in the character overview.", len(issues)-len(shown))
			}
			msgbox(message, MB_OK|MB_ICONWARNING)
		}
	case ID_SEARCH:
		selectCatalogKind("all")
		set(a.controls[ID_SEARCHTEXT], "")
		a.search()
		user32.NewProc("SetFocus").Call(a.controls[ID_SEARCHTEXT])
	case ID_BROWSE_SKILLS:
		a.sync()
		v := viewportState(window)
		v.x, v.y = 0, 0
		currentPage = 1
		selectCatalogKind("skills")
		set(a.controls[ID_SEARCHTEXT], strings.TrimSpace(get(a.controls[ID_SKILLNAME])))
		if rating, err := strconv.Atoi(strings.TrimSpace(get(a.controls[ID_SKILLRATING]))); err == nil && rating >= 1 && rating <= 6 {
			set(a.controls[ID_CATALOG_RATING], strconv.Itoa(rating))
		}
		a.search()
		a.updateOverview()
		refreshMainPage()
		layoutCurrentWindow()
		user32.NewProc("SetFocus").Call(a.controls[ID_SEARCHTEXT])
	case ID_CUSTOM_WEAPON:
		openCustomShopImport("weapon")
	case ID_CUSTOM_VEHICLE:
		openCustomShopImport("vehicle")
	case ID_DESIGN_WEAPON:
		openBookDesigner("weapon")
	case ID_DESIGN_VEHICLE:
		openBookDesigner("vehicle")
	case ID_SKILL_LIST:
		openSkillListEditor()
	case ID_AREA_KNOWLEDGE:
		openAreaKnowledgeEditor()
	case ID_SKILL:
		a.sync()
		n := strings.TrimSpace(get(a.controls[ID_SKILLNAME]))
		rating, e := strconv.Atoi(get(a.controls[ID_SKILLRATING]))
		if e != nil {
			msgbox("Enter a skill name and rating from 1 to 6.", MB_OK|MB_ICONWARNING)
			return
		}
		if err := a.quickAddListedSkill(n, rating); err != nil {
			msgbox(err.Error(), MB_OK|MB_ICONWARNING)
			return
		}
		a.dirty = true
		a.update()
		set(a.controls[ID_SKILLNAME], "")
		set(a.controls[ID_STATUS], fmt.Sprintf("Added %s at rating %d  |  Unsaved changes", n, rating))
	case ID_ADD:
		a.sync()
		item, selected := a.selectedCatalogItem()
		if !selected {
			return
		}
		if item.Kind == "skills" {
			rating, err := strconv.Atoi(strings.TrimSpace(get(a.controls[ID_CATALOG_RATING])))
			if err != nil || rating < 1 || rating > 6 {
				msgbox("Enter a skill rating from 1 to 6.", MB_OK|MB_ICONWARNING)
				return
			}
			if err := a.addCatalogSkill(*item, rating); err != nil {
				msgbox(err.Error(), MB_OK|MB_ICONWARNING)
				return
			}
			a.dirty = true
			a.update()
			set(a.controls[ID_STATUS], fmt.Sprintf("Added %s at rating %d  |  Unsaved changes", item.Name, rating))
			return
		}
		approved := send(a.controls[ID_GM_APPROVAL], BM_GETCHECK, 0, 0) == BST_CHECKED
		var price *int
		if item.RequiresGMPrice() {
			value, err := strconv.Atoi(strings.TrimSpace(get(a.controls[ID_GM_PRICE])))
			if err == nil {
				price = &value
			}
		}
		if err := a.char.AddPlayerItemWithApproval(*item, approved, price); err != nil {
			msgbox(err.Error(), MB_OK|MB_ICONWARNING)
			return
		}
		a.resetGMApproval()
		a.dirty = true
		a.update()
		set(a.controls[ID_STATUS], fmt.Sprintf("Added %s  |  Unsaved changes", item.Name))
	case ID_REMOVE:
		openContents()
	case ID_SAVE:
		a.sync()
		path := a.savePath
		if path == "" {
			path = pickFile(true, "RunnerForge Character (*.nsrcg2.json)\x00*.nsrcg2.json\x00JSON Files (*.json)\x00*.json\x00\x00", "json")
		}
		if path == "" {
			return
		}
		if e := srcapp.SaveJSON(path, a.char); e != nil {
			msgbox("Save failed: "+e.Error(), MB_OK|MB_ICONWARNING)
		} else {
			a.savePath = path
			a.dirty = false
			a.updateStatus()
			set(a.controls[ID_STATUS], "Saved  |  "+filepath.Base(path))
		}
	case ID_OPEN:
		if !a.beforeReplace() {
			return
		}
		path := pickFile(false, "RunnerForge Character (*.json)\x00*.json\x00All files (*.*)\x00*.*\x00\x00", "")
		if path == "" {
			return
		}
		c, e := srcapp.LoadJSON(path)
		if e != nil {
			msgbox("Open failed: "+e.Error(), MB_OK|MB_ICONWARNING)
		} else {
			a.char = c
			a.savePath = path
			a.populate()
		}
	case ID_IMPORT:
		if !a.beforeReplace() {
			return
		}
		path := pickFile(false, "Legacy NSRCG Character (*.sr3)\x00*.sr3\x00All files (*.*)\x00*.*\x00\x00", "")
		if path == "" {
			return
		}
		c, e := srcapp.ReadLegacy(path)
		if e != nil {
			msgbox("Import failed: "+e.Error(), MB_OK|MB_ICONWARNING)
		} else {
			a.char = c
			a.savePath = ""
			a.populate()
			validation := len(c.Validate())
			availability := len(c.EquipmentAvailabilityReview())
			message := fmt.Sprintf("Imported .sr3 character.\r\n\r\n%d validation findings; %d availability advisories.", validation, availability)
			if notes := len(c.LegacyWarnings); notes > 0 {
				message += fmt.Sprintf("\r\n%d import notes.", notes)
			}
			message += "\r\n\r\nUse Validate for creation findings and Export HTML for the full review. The original .sr3 remains unchanged; its contents are retained when you save."
			flags := uintptr(MB_OK)
			if validation+availability+len(c.LegacyWarnings) > 0 {
				flags |= MB_ICONWARNING
			}
			msgbox(message, flags)
		}
	case ID_HTML:
		a.sync()
		path := pickFile(true, "HTML Character Sheet (*.html)\x00*.html\x00\x00", "html")
		if path == "" {
			return
		}
		if e := a.char.SaveHTML(path); e != nil {
			msgbox("HTML export failed: "+e.Error(), MB_OK|MB_ICONWARNING)
		} else {
			msgbox("HTML character sheet exported.", MB_OK)
		}
	case ID_PDF:
		a.sync()
		path := pickFile(true, "PDF Character Sheet (*.pdf)\x00*.pdf\x00\x00", "pdf")
		if path == "" {
			return
		}
		if e := a.char.SavePDF(path); e != nil {
			msgbox("PDF export failed: "+e.Error(), MB_OK|MB_ICONWARNING)
		} else {
			msgbox("PDF character sheet exported.", MB_OK)
		}
	}
}
func wndProc(hwnd uintptr, ev uint32, wp, lp uintptr) uintptr {
	if viewportMessage(hwnd, ev, wp, lp) {
		return 0
	}
	switch ev {
	case WM_CREATE:
		window = hwnd
		cat, e := srcapp.LoadCatalogue()
		if e != nil {
			msgbox("Could not load bundled catalog: "+e.Error(), MB_OK|MB_ICONWARNING)
			return 0
		}
		app = &application{char: srcapp.NewCharacter(), baseCatalog: cat, catalog: cat, skillList: srcapp.NewSkillList(), controls: map[int]uintptr{}}
		if list, err := srcapp.LoadStoredSkillList(); err == nil {
			if err = app.installSkillList(list, false); err != nil {
				msgbox("Could not use saved skill list: "+err.Error(), MB_OK|MB_ICONWARNING)
			}
		} else {
			msgbox("Could not load saved skill list: "+err.Error(), MB_OK|MB_ICONWARNING)
		}
		setupUI()
		return 0
	case 0x0024: // WM_GETMINMAXINFO
		applyResizeLimits(hwnd, lp)
		return 0
	case 0x0005: // WM_SIZE
		if wp != 1 && app != nil && hwnd == window {
			layoutCurrentWindow()
		}
		return 0
	case 0x0014: // WM_ERASEBKGND
		paintWorkspace(hwnd, wp)
		return 1
	case 0x002b: // WM_DRAWITEM
		if drawModernButton(hwnd, lp) {
			return 1
		}
	case 0x0133, 0x0134: // WM_CTLCOLOREDIT / LISTBOX
		return styleEditColor(wp)
	case 0x0138:
		return mainStatic(wp, lp)
	case WM_COMMAND:
		if app == nil {
			return 0
		}
		id := int(wp & 0xFFFF)
		notif := int((wp >> 16) & 0xFFFF)
		if id == ID_SETUP_PAGE || id == ID_CATALOG_PAGE {
			v := viewportState(hwnd)
			v.x, v.y = 0, 0
			if id == ID_SETUP_PAGE {
				currentPage = 0
			} else {
				currentPage = 1
				app.update()
			}
			refreshMainPage()
			layoutCurrentWindow()
			app.updateOverview()
		} else if id == ID_RESULTS && notif == 1 {
			app.resetGMApproval()
			app.refreshCatalogSelection()
		} else if (id == ID_SEARCHTEXT && notif == EN_CHANGE || id == ID_KIND && notif == CBN_SELCHANGE) && !app.loading {
			app.search()
		} else if id == ID_GM_APPROVAL || id == ID_GM_PRICE {
			// Acquisition input is transient; approval is saved only on the purchased item.
		} else if id == ID_CATALOG_RATING {
			if notif == EN_CHANGE && !app.loading {
				app.refreshCatalogSkillCost(app.char)
			}
		} else if id >= ID_ATTR_UP && id < ID_ATTR_UP+len(attrs) && notif == 0 {
			stepRating(app.controls[ID_ATTR+id-ID_ATTR_UP], 1, 1, 6)
		} else if id >= ID_ATTR_DOWN && id < ID_ATTR_DOWN+len(attrs) && notif == 0 {
			stepRating(app.controls[ID_ATTR+id-ID_ATTR_DOWN], -1, 1, 6)
		} else if id == ID_SKILLRATING_UP && notif == 0 {
			stepRating(app.controls[ID_SKILLRATING], 1, 1, 6)
		} else if id == ID_SKILLRATING_DOWN && notif == 0 {
			stepRating(app.controls[ID_SKILLRATING], -1, 1, 6)
		} else if id == ID_CATALOG_RATING_UP && notif == 0 {
			stepRating(app.controls[ID_CATALOG_RATING], 1, 1, 6)
		} else if id == ID_CATALOG_RATING_DOWN && notif == 0 {
			stepRating(app.controls[ID_CATALOG_RATING], -1, 1, 6)
		} else if id == ID_STRESS_RULES && notif == 0 && !app.loading {
			app.dirty = true
			app.update()
		} else if id == ID_ALBINO && notif == 0 && !app.loading {
			app.dirty = true
			refreshMainPage()
			app.updateOverview()
			app.updateStatus()
		} else if id == ID_BROWSE_SKILLS || id == ID_CUSTOM_WEAPON || id == ID_CUSTOM_VEHICLE || id == ID_SKILL_LIST || id == ID_AREA_KNOWLEDGE || id >= 100 && id <= ID_EDIT_RACE {
			app.perform(id)
		} else if !app.loading && (notif == EN_CHANGE || notif == CBN_SELCHANGE) && id != ID_SUMMARY && id != ID_SEARCHTEXT && id != ID_RESULTS {
			app.dirty = true
			app.updateStatus()
			if id == ID_METHOD {
				refreshMainPage()
			}
			if currentPage == 0 {
				app.updateOverview()
			}
		}
		return 0
	case WM_CLOSE:
		if app != nil && !app.beforeReplace() {
			return 0
		}
		procDestroy.Call(hwnd)
		return 0
	case WM_DESTROY:
		delete(windowViewports, hwnd)
		procQuit.Call(0)
		return 0
	}
	r, _, _ := procDef.Call(hwnd, uintptr(ev), wp, lp)
	return r
}
func main() {
	runtime.LockOSThread()
	if err := showStartupSplash(); err != nil {
		fmt.Println("RunnerForge splash:", err)
	}
	initUIStyle()
	defer func() {
		for _, f := range uiFonts {
			if f != 0 {
				gdi32.NewProc("DeleteObject").Call(f)
			}
		}
		for _, b := range []uintptr{uiBackground, uiWhite, uiHeaderBrush} {
			if b != 0 {
				gdi32.NewProc("DeleteObject").Call(b)
			}
		}
	}()
	inst, _, _ := procModule.Call(0)
	class := ptr("NSRCGIIWindow")
	iconSize := user32.NewProc("GetSystemMetrics")
	loadIcon := user32.NewProc("LoadImageW")
	largeWidth, _, _ := iconSize.Call(SM_CXICON)
	largeHeight, _, _ := iconSize.Call(SM_CYICON)
	smallWidth, _, _ := iconSize.Call(SM_CXSMICON)
	smallHeight, _, _ := iconSize.Call(SM_CYSMICON)
	largeIcon, _, _ := loadIcon.Call(inst, 1, IMAGE_ICON, largeWidth, largeHeight, LR_SHARED)
	smallIcon, _, _ := loadIcon.Call(inst, 1, IMAGE_ICON, smallWidth, smallHeight, LR_SHARED)
	wc := wndclassex{Style: CS_HREDRAW | CS_VREDRAW, WndProc: syscall.NewCallback(wndProc), Instance: inst, Icon: largeIcon, IconSm: smallIcon, Background: uiBackground, ClassName: class}
	wc.CbSize = uint32(unsafe.Sizeof(wc))
	v, _, e := procReg.Call(uintptr(unsafe.Pointer(&wc)))
	if v == 0 {
		fmt.Println("Register window class failed", e)
		return
	}
	bounds := workArea()
	width := min(1240, int(bounds.Right-bounds.Left))
	height := min(840, int(bounds.Bottom-bounds.Top))
	hwnd, _, e := procCreate.Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(ptr(title))), WS_OVERLAPPEDWINDOW|WS_VISIBLE|windowScrollStyles|0x02000000, uintptr(bounds.Left), uintptr(bounds.Top), uintptr(width), uintptr(height), 0, 0, inst, 0)
	if hwnd == 0 {
		fmt.Println("Window creation failed", e)
		return
	}
	window = hwnd
	procShow.Call(hwnd, SW_SHOW)
	procUpdate.Call(hwnd)
	var m msg
	for {
		r, _, _ := procGetMsg.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		dialog := window
		if raceWindow != 0 {
			dialog = raceWindow
		}
		if contentsWindow != 0 {
			dialog = contentsWindow
		}
		if quoteWindow != 0 {
			dialog = quoteWindow
		}
		getFocus := user32.NewProc("GetFocus")
		before, _, _ := getFocus.Call()
		handled, _, _ := user32.NewProc("IsDialogMessageW").Call(dialog, uintptr(unsafe.Pointer(&m)))
		if handled != 0 {
			after, _, _ := getFocus.Call()
			if m.Message == 0x0100 && before != after {
				revealFocusedControl(dialog, after)
			}
			continue
		}
		procTranslate.Call(uintptr(unsafe.Pointer(&m)))
		procDispatch.Call(uintptr(unsafe.Pointer(&m)))
	}
}

// Reset approval on each selection/search/character change and after acquisition.
func (a *application) resetGMApproval() {
	send(a.controls[ID_GM_APPROVAL], BM_SETCHECK, 0, 0)
	set(a.controls[ID_GM_PRICE], "")
	a.refreshGMApproval()
}
func (a *application) refreshGMApproval() {
	if a.controls[ID_GM_APPROVAL] == 0 {
		return
	}
	index := send(a.controls[ID_RESULTS], LB_GETCURSEL, 0, 0)
	selected := !invalidSelection(index) && index < uintptr(len(a.matches))
	required, price := false, false
	if selected {
		required = a.matches[index].RequiresGMApproval() && a.matches[index].Kind != "skills"
		price = a.matches[index].RequiresGMPrice()
	}
	mainVisible(ID_GM_APPROVAL, currentPage != 0 && required)
	mainVisible(ID_GM_PRICE_LABEL, currentPage != 0 && price)
	mainVisible(ID_GM_PRICE, currentPage != 0 && price)
}
