//go:build windows

package main

import (
	"fmt"
	"math"
	"nsrcgii/srcapp"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

var contentsWindow uintptr
var contentsFields map[int]uintptr
var contentsLabels map[int]uintptr
var contentsRegistered bool
var contentsGroup string
var contentsIndex = -1
var contentsLoading bool
var contentsDirty bool
var contentsImportType string
var contentsAreaEntry bool
var contentsDesignIndices []int

func editorGroups() []string {
	return append([]string{"Skills", "Skill list", "Detailed lifestyle", "Vehicle designer", "Weapon designer", "Character", "Attributes", "Ghoul creation", "Shapeshifter creation", "Implant installation", "Implant network", "Initiative profiles", "Cyberdeck loadout"}, srcapp.PossessionGroups...)
}
func openSkillListEditor() {
	if contentsWindow != 0 && !contentsMayDiscard(contentsWindow) {
		return
	}
	openContents()
	if contentsWindow == 0 {
		return
	}
	contentsGroup = "Skill list"
	contentsAreaEntry = false
	for i, group := range editorGroups() {
		if group == contentsGroup {
			send(contentsFields[1], CB_SETCURSEL, uintptr(i), 0)
			break
		}
	}
	contentsRefresh()
}

func openAreaKnowledgeEditor() {
	if contentsWindow != 0 && !contentsMayDiscard(contentsWindow) {
		return
	}
	openContents()
	if contentsWindow == 0 {
		return
	}
	contentsGroup = "Skills"
	contentsAreaEntry = true
	contentsIndex = -1
	send(contentsFields[1], CB_SETCURSEL, 0, 0)
	contentsRefresh()
}

func openContents() {
	if contentsWindow != 0 {
		return
	}
	app.sync()
	class := ptr("RunnerForgeContents")
	inst, _, _ := procModule.Call(0)
	if !contentsRegistered {
		wc := wndclassex{WndProc: syscall.NewCallback(contentsProc), Instance: inst, Background: uiBackground, ClassName: class}
		wc.CbSize = uint32(unsafe.Sizeof(wc))
		if ok, _, _ := procReg.Call(uintptr(unsafe.Pointer(&wc))); ok == 0 {
			msgbox("Could not open character editor", MB_ICONWARNING)
			return
		}
		contentsRegistered = true
	}
	bounds := editorWindowBounds(window, 980, 765)
	contentsWindow, _, _ = procCreate.Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(ptr("Character entries — RunnerForge"))), (WS_OVERLAPPEDWINDOW&^0x00020000)|WS_VISIBLE|windowScrollStyles|0x02000000, uintptr(bounds.x), uintptr(bounds.y), uintptr(bounds.w), uintptr(bounds.h), window, 0, inst, 0)
	if contentsWindow != 0 {
		user32.NewProc("EnableWindow").Call(window, 0)
	}
}
func openCustomShopImport(kind string) {
	if kind != "vehicle" && kind != "weapon" {
		return
	}
	if contentsWindow != 0 && !contentsMayDiscard(contentsWindow) {
		return
	}
	openContents()
	if contentsWindow == 0 {
		return
	}
	contentsGroup = "Gear"
	contentsAreaEntry = false
	if kind == "vehicle" {
		contentsGroup = "Vehicles"
	}
	for i, group := range editorGroups() {
		if group == contentsGroup {
			send(contentsFields[1], CB_SETCURSEL, uintptr(i), 0)
			break
		}
	}
	contentsImportType = kind
	contentsRefresh()
}
func contentCtl(parent uintptr, class, label string, style uint32, x, y, w, h, id int) uintptr {
	ex, style := modernControlStyle(class, style)
	v, _, _ := procCreate.Call(ex, uintptr(unsafe.Pointer(ptr(class))), uintptr(unsafe.Pointer(ptr(label))), uintptr(style|WS_CHILD|WS_VISIBLE), uintptr(x), uintptr(y), uintptr(w), uintptr(h), parent, uintptr(id), 0, 0)
	setUIFont(v, 0)
	styleInput(v, class)
	if id > 0 {
		contentsFields[id] = v
	}
	return v
}
func contentComboValue(id int) string {
	h := contentsFields[id]
	i := send(h, CB_GETCURSEL, 0, 0)
	if invalidSelection(i) {
		return ""
	}
	b := make([]uint16, 256)
	send(h, CB_GETLBTEXT, i, uintptr(unsafe.Pointer(&b[0])))
	return syscall.UTF16ToString(b)
}
func selectContentCombo(id int, value string) {
	h := contentsFields[id]
	index := send(h, CB_FINDSTRINGEXACT, ^uintptr(0), uintptr(unsafe.Pointer(ptr(value))))
	if int32(index) < 0 {
		index = 0
	}
	send(h, CB_SETCURSEL, index, 0)
}
func contentsRefresh() {
	contentsLoading = true
	defer func() { contentsLoading = false; layoutContentFields() }()
	list := contentsFields[2]
	send(list, LB_RESETCONTENT, 0, 0)
	contentsDesignIndices = nil
	if contentsGroup == "Skills" {
		longest := 0
		for _, s := range app.char.Skills {
			label := fmt.Sprintf("%s  %d  [%s]", s.Name, s.Rating, app.char.SkillLinkDisplay(s))
			if !app.char.Career {
				if cost, ok := app.char.SkillPointCost(s); ok {
					label += fmt.Sprintf("  •  %d %s pts", cost, s.Class())
				} else {
					label += "  •  cost pending"
				}
			}
			if specs := s.SpecializationText(); specs != "" {
				label += " (" + specs + ")"
			}
			if len(s.Maneuvers) > 0 {
				label += "  •  " + strings.Join(s.Maneuvers, ", ")
			}
			send(list, LB_ADDSTRING, 0, uintptr(unsafe.Pointer(ptr(label))))
			longest = max(longest, len([]rune(label)))
		}
		send(list, 0x0194, uintptr(longest*9+20), 0) // horizontal extent
		set(contentsFields[116], skillSpendSummary(app.char, false))
	} else if contentsGroup == "Skill list" {
		longest := 0
		for _, skill := range app.skillList.Skills {
			label := fmt.Sprintf("%s  [%s: %s]", skill.Name, skill.Category, skill.LinkedAttribute)
			send(list, LB_ADDSTRING, 0, uintptr(unsafe.Pointer(ptr(label))))
			longest = max(longest, len([]rune(label)))
		}
		send(list, 0x0194, uintptr(longest*9+20), 0)
	} else if contentsGroup == "Detailed lifestyle" {
		for _, p := range app.char.Lifestyles {
			label := p.Name
			if p.DetailedLifestyle != nil && p.UnitCost != nil {
				label += fmt.Sprintf("  •  %d points, ¥%d/month", p.DetailedLifestyle.Points(), *p.UnitCost)
			}
			send(list, LB_ADDSTRING, 0, uintptr(unsafe.Pointer(ptr(label))))
		}
	} else if contentsGroup == "Vehicle designer" || contentsGroup == "Weapon designer" {
		var possessions []srcapp.Possession
		if contentsGroup == "Vehicle designer" {
			possessions = app.char.Vehicles
		} else {
			possessions = app.char.Gear
		}
		for i, p := range possessions {
			if (contentsGroup == "Vehicle designer" && p.VehicleDesign != nil) || (contentsGroup == "Weapon designer" && p.WeaponDesign != nil) {
				contentsDesignIndices = append(contentsDesignIndices, i)
				label := p.Name
				if p.UnitCost != nil {
					label += fmt.Sprintf("  •  ¥%d", *p.UnitCost)
				}
				send(list, LB_ADDSTRING, 0, uintptr(unsafe.Pointer(ptr(label))))
			}
		}
	} else if contentsGroup == "Implant network" {
		for _, p := range app.char.Cyberware {
			label := p.Name
			if p.NetworkID != "" {
				label += " [" + p.NetworkID + "]"
			}
			send(list, LB_ADDSTRING, 0, uintptr(unsafe.Pointer(ptr(label))))
		}
	} else if contentsGroup == "Implant installation" {
		for _, p := range app.char.Cyberware {
			label := p.Name
			if p.InstallID != "" {
				label += " [" + p.InstallID + "]"
			}
			if p.InstalledIn != "" {
				label += " → " + p.InstalledIn
			}
			send(list, LB_ADDSTRING, 0, uintptr(unsafe.Pointer(ptr(label))))
		}
	} else if contentsGroup == "Attributes" {
		for _, name := range attrs {
			send(list, LB_ADDSTRING, 0, uintptr(unsafe.Pointer(ptr(name))))
		}
	} else if contentsGroup == "Shapeshifter creation" {
		send(list, LB_ADDSTRING, 0, uintptr(unsafe.Pointer(ptr("Shapeshifter forms and purchases"))))
	} else if contentsGroup == "Ghoul creation" {
		send(list, LB_ADDSTRING, 0, uintptr(unsafe.Pointer(ptr("Starting ghoul settings"))))
	} else if contentsGroup == "Cyberdeck loadout" {
		send(list, LB_ADDSTRING, 0, uintptr(unsafe.Pointer(ptr("Selected cyberdeck and utility loadout"))))
	} else if contentsGroup == "Initiative profiles" {
		send(list, LB_ADDSTRING, 0, uintptr(unsafe.Pointer(ptr("Reflex and Matrix settings"))))
	} else if contentsGroup == "Character" {
		send(list, LB_ADDSTRING, 0, uintptr(unsafe.Pointer(ptr("Character details"))))
	} else {
		for i, p := range *app.char.Possessions(contentsGroup) {
			label := p.Name
			if contentsGroup == "Adept powers" {
				if cost, known := app.char.AdeptPowerCost(i, p.Rating); known {
					label += fmt.Sprintf(" — L%d / %g PP", p.Rating, cost)
				}
			}
			send(list, LB_ADDSTRING, 0, uintptr(unsafe.Pointer(ptr(label))))
		}
	}
	contentsIndex = -1
	if contentsGroup == "Character" {
		set(contentsFields[100], "Begin career")
	} else if contentsGroup == "Skill list" {
		set(contentsFields[100], "New skill")
	} else {
		set(contentsFields[100], "New entry")
	}
	contentsLoad()
}
func contentsLoad() {
	enable := user32.NewProc("EnableWindow")
	procShow.Call(contentsFields[109], 0)
	skillControls := uintptr(0)
	if contentsGroup == "Skills" && !app.char.Career {
		skillControls = SW_SHOW
	}
	for _, id := range []int{117, 118} {
		procShow.Call(contentsFields[id], skillControls)
	}
	summaryControls := skillControls
	if contentsGroup == "Detailed lifestyle" || designGroup() {
		summaryControls = SW_SHOW
	}
	procShow.Call(contentsFields[116], summaryControls)
	if designGroup() {
		set(contentsFields[120], "Book frames and options…")
	}
	showDesignHelp := uintptr(0)
	if designGroup() {
		showDesignHelp = SW_SHOW
	}
	procShow.Call(contentsFields[120], showDesignHelp)
	for _, id := range []int{107, 108, 111, 112, 113} {
		show := uintptr(0)
		if contentsGroup == "Skill list" {
			show = SW_SHOW
		}
		procShow.Call(contentsFields[id], show)
	}
	for _, id := range []int{114, 115} {
		show := uintptr(0)
		if contentsGroup == "Skill list" {
			show = SW_SHOW
		}
		procShow.Call(contentsFields[id], show)
	}
	selectedImportApproved := contentsGroup == "Skills" && app.char.CannonMartialArts
	if (contentsGroup == "Gear" || contentsGroup == "Vehicles") && contentsIndex >= 0 {
		list := *app.char.Possessions(contentsGroup)
		if contentsIndex < len(list) {
			contentsImportType = list[contentsIndex].CustomShopType
			selectedImportApproved = list[contentsIndex].CustomShopAuthorized
		}
	}
	for _, id := range []int{100, 101, 102} {
		allowed := uintptr(1)
		if ((contentsGroup == "Initiative profiles" || contentsGroup == "Cyberdeck loadout") && id != 101) || contentsGroup == "Attributes" || ((contentsGroup == "Implant installation" || contentsGroup == "Implant network") && (id != 101 || contentsIndex < 0)) || ((contentsGroup == "Ghoul creation" || contentsGroup == "Shapeshifter creation") && (id != 101 || (contentsGroup == "Ghoul creation" && app.char.Career))) {
			allowed = 0
		}
		enable.Call(contentsFields[id], allowed)
	}
	set(contentsFields[104], "Raise skill (karma)")
	show := uintptr(0)
	if contentsGroup == "Skills" || contentsGroup == "Attributes" {
		show = SW_SHOW
	}
	procShow.Call(contentsFields[104], show)
	show = 0
	if contentsGroup == "Skills" {
		show = SW_SHOW
	}
	procShow.Call(contentsFields[105], show)
	show = 0
	if contentsGroup == "Skills" && app.char.CannonMartialArts && app.char.Career && contentsIndex >= 0 {
		if _, _, style := srcapp.MartialArtsStyle(app.char.Skills[contentsIndex].Name); style {
			show = SW_SHOW
		}
	}
	procShow.Call(contentsFields[119], show)
	show = 0
	if contentsGroup == "Cyberdeck loadout" {
		show = SW_SHOW
	}
	procShow.Call(contentsFields[106], show)
	if contentsGroup == "Attributes" {
		set(contentsFields[104], "Raise attribute (karma)")
	}

	contentsLoading = true
	defer func() { contentsLoading = false; contentsDirty = false; layoutContentFields() }()
	for id := 10; id <= 17; id++ {
		set(contentsFields[id], "")
	}
	for _, id := range []int{10, 11, 12, 13, 14, 15, 16} {
		send(contentsFields[id], 0x00CF, 0, 0)
	} // reset read-only flags when changing groups
	if contentsGroup == "Detailed lifestyle" {
		loadDetailedLifestyleContents()
		return
	}
	if designGroup() {
		loadDesignContents()
		return
	}
	if contentsGroup == "Cyberdeck loadout" {
		loadDeckContents()
		return
	}
	if contentsGroup == "Initiative profiles" {
		loadInitiativeContents()
		return
	}
	if contentsGroup == "Implant network" {
		loadImplantNetwork()
		return
	}
	if contentsGroup == "Implant installation" {
		loadImplantInstallation()
		return
	}
	labels := map[int]string{10: "Name", 11: "Rating / Force (0 if unused)", 12: "Source", 13: "Modifiers (RCT / INI supported)", 14: "Essence cost (cyberware)", 15: "Notes", 16: "Unit price ¥ (blank = unresolved)", 17: "Quantity"}
	if contentsGroup == "Contacts" {
		labels[16] = "Purchase price ¥ (0 = free, blank = unresolved)"
	}
	if contentsGroup == "Lifestyles" {
		labels[16] = "Price per paid period ¥ (blank = unresolved)"
		labels[17] = "Paid periods (1 for a lump-sum purchase)"
	}
	if contentsImportType != "" {
		labels[12] = "Shop / source (optional)"
		labels[15] = "Custom " + contentsImportType + " statistics and modifications (enter manually)"
		labels[16] = "Shop price ¥ (required)"
	}
	if contentsGroup == "Shapeshifter creation" {
		loadShapeshifterContents()
		return
	}
	if contentsGroup == "Ghoul creation" {
		send(contentsFields[15], 0x00CF, 1, 0)
		ghoulLabels := map[int]string{10: "Character type: Ghoul or None", 11: "Third-stage test successes (enter actual result)", 12: "GM attribute alternative approved: yes / no", 13: "Two-point sacrifices (comma-separated attributes)", 15: "Companion pp.33–34"}
		for id := 10; id <= 17; id++ {
			show := uintptr(0)
			if label, ok := ghoulLabels[id]; ok {
				set(contentsLabels[id], label)
				show = 5
			}
			procShow.Call(contentsLabels[id], show)
			procShow.Call(contentsFields[id], show)
		}
		set(contentsFields[10], "None")
		set(contentsFields[11], "0")
		set(contentsFields[12], "no")
		if g := app.char.Ghoul; g != nil {
			set(contentsFields[10], "Ghoul")
			set(contentsFields[11], strconv.Itoa(g.Successes))
			if g.GMAlternative {
				set(contentsFields[12], "yes")
			}
			set(contentsFields[13], strings.Join(g.Sacrifices, ", "))
		}
		set(contentsFields[15], fmt.Sprintf("Build the ordinary character first. Roll %d dice against TN 6 (Willpower + 2); no Karma. Ghoul costs +10 BP. If Intelligence/Charisma fall below 1, the GM may permit a two-point sacrifice per lost point. Choices lock at career start. Starting implants are post-transformation.", app.char.GhoulTestDice()))
		return
	}
	if contentsGroup == "Attributes" {
		for id := 10; id <= 17; id++ {
			show := uintptr(0)
			if id <= 11 {
				show = 5
			}
			procShow.Call(contentsLabels[id], show)
			procShow.Call(contentsFields[id], show)
		}
		set(contentsLabels[10], "Attribute")
		if app.char.Shapeshifter != nil {
			set(contentsLabels[10], "Attribute (active "+app.char.Shapeshifter.Form+" form)")
		}
		set(contentsLabels[11], "Current natural rating")
		if contentsIndex >= 0 && contentsIndex < len(attrs) {
			name := attrs[contentsIndex]
			set(contentsFields[10], name)
			set(contentsFields[11], strconv.Itoa(app.char.BiologicalNaturalAttribute(name)))
		}
		contentsDirty = false
		return
	}
	if contentsGroup == "Character" {
		labels = map[int]string{10: "Real name (optional)", 11: "Unspent karma", 12: "Karma pool", 13: "Spell Points purchased (¥25,000 each)", 14: "Spell Points sold (5 for 1 BP)", 15: "Character notes", 16: "Extra Knowledge BP (optional)", 17: "Tradition / aspect"}
		for id, label := range labels {
			set(contentsLabels[id], label)
			procShow.Call(contentsLabels[id], 5)
			procShow.Call(contentsFields[id], 5)
		}
		set(contentsFields[10], app.char.RealName)
		set(contentsFields[11], strconv.Itoa(app.char.Karma))
		set(contentsFields[12], strconv.Itoa(app.char.KarmaPool))
		set(contentsFields[13], strconv.Itoa(app.char.SpellPointsPurchased))
		set(contentsFields[14], strconv.Itoa(app.char.SpellPointsSold))
		set(contentsFields[15], app.char.Notes)
		set(contentsFields[16], strconv.Itoa(extraKnowledge(app.char)))
		set(contentsFields[17], app.char.Tradition)
		return
	}
	if contentsGroup == "Skill list" {
		labels = map[int]string{10: "Skill name", 11: "Category", 12: "Linked attribute", 13: "Group (optional)"}
		for id := 10; id <= 17; id++ {
			label, exists := labels[id]
			show := uintptr(0)
			if exists {
				show = SW_SHOW
			}
			set(contentsLabels[id], label)
			procShow.Call(contentsLabels[id], show)
			procShow.Call(contentsFields[id], show)
		}
		procShow.Call(contentsFields[11], 0)
		procShow.Call(contentsFields[12], 0)
		skill := srcapp.SkillDefinition{Category: "Knowledge"}
		if contentsIndex >= 0 && contentsIndex < len(app.skillList.Skills) {
			skill = app.skillList.Skills[contentsIndex]
		}
		set(contentsFields[10], skill.Name)
		selectContentCombo(114, skill.Category)
		linked := skill.LinkedAttribute
		if skill.Category != "Active" {
			linked = "Intelligence"
		}
		selectContentCombo(115, linked)
		user32.NewProc("EnableWindow").Call(contentsFields[115], boolToUintptr(skill.Category == "Active"))
		set(contentsFields[13], skill.Group)
		modeIndex := map[string]uintptr{"bundled": 0, "extend": 1, "replace": 2}[app.skillList.Mode]
		send(contentsFields[111], CB_SETCURSEL, modeIndex, 0)
		set(contentsFields[112], fmt.Sprintf("%s — %d custom skills", app.skillList.Name, len(app.skillList.Skills)))
		return
	}
	skill := contentsGroup == "Skills"
	pointEntry := contentsGroup == "Adept powers" || contentsGroup == "Edges / Flaws"
	if contentsGroup == "Cyberware" {
		labels[12] = "Grade: Basic, Alpha, Beta, Delta (used prefix)"
		labels[14] = "Base Essence cost (before grade)"
		labels[16] = "Base unit price (before grade)"
	}
	if contentsGroup == "Bioware" {
		labels[12] = "Quality: Catalog, Basic, Cultured, Used"
		labels[14] = "Base Bio Index (blank = unresolved)"
		labels[16] = "Base unit price (before quality)"
	}
	if pointEntry {
		labels[16] = "Total point cost (Flaws: negative)"
	}
	if contentsGroup == "Adept powers" && contentsIndex >= 0 {
		if _, known := app.char.AdeptPowerCost(contentsIndex, 1); known {
			labels[16] = "Power Points (calculated from level)"
			if _, ok := app.char.AdeptPowers[contentsIndex].PhysicalAdeptModifier(1); ok {
				labels[13] = "Attribute increase (calculated)"
				labels[11] = "Power level"
				send(contentsFields[13], 0x00CF, 1, 0)
			}
			send(contentsFields[16], 0x00CF, 1, 0)
		}
	}
	if skill {
		labels[11] = "Base rating (after specialization)"
		labels[12] = "Category: Active, Knowledge, Language"
		labels[13] = "Specialization (optional)"
		labels[14] = "Linked attribute (blank = catalog)"
		if contentsAreaEntry {
			labels[10] = "Area (e.g. Greater New Orleans or Bourbon Street)"
			labels[12] = "Category: Knowledge"
			labels[14] = "Linked attribute: Intelligence"
		}
		labels[15] = "Cannon Companion maneuvers (comma-separated; optional rules)"
	}
	for id, label := range labels {
		set(contentsLabels[id], label)
		show := uintptr(5)
		if skill && id >= 16 {
			show = 0
		}
		if skill && id == 15 && !app.char.CannonMartialArts {
			show = 0
		}
		procShow.Call(contentsLabels[id], show)
		procShow.Call(contentsFields[id], show)
	}
	if skill {
		s := srcapp.Rated{Rating: 1, Category: "Active"}
		if contentsIndex >= 0 && contentsIndex < len(app.char.Skills) {
			s = app.char.Skills[contentsIndex]
		}
		set(contentsFields[10], s.Name)
		set(contentsFields[11], strconv.Itoa(s.Rating))
		set(contentsFields[12], s.Class())
		set(contentsFields[13], s.Specialization)
		set(contentsFields[14], s.LinkedAttribute)
		set(contentsFields[15], strings.Join(s.Maneuvers, ", "))
		if contentsAreaEntry {
			set(contentsFields[10], "")
			set(contentsFields[12], "Knowledge")
			set(contentsFields[14], "Intelligence")
			send(contentsFields[12], 0x00CF, 1, 0)
			send(contentsFields[14], 0x00CF, 1, 0)
		} else {
			set(contentsLabels[14], "Linked attribute: "+app.char.SkillLinkDisplay(s)+" (blank = catalog)")
		}
		refreshSkillDraftCost()
	} else {
		p := srcapp.Possession{Quantity: 1}
		list := *app.char.Possessions(contentsGroup)
		if contentsIndex >= 0 && contentsIndex < len(list) {
			p = list[contentsIndex]
		}
		set(contentsFields[10], p.Name)
		set(contentsFields[11], strconv.Itoa(p.Rating))
		if level := p.FixedMuscleRating(); level > 0 && (contentsGroup == "Cyberware" || contentsGroup == "Bioware") {
			set(contentsFields[11], strconv.Itoa(level))
			set(contentsLabels[11], "Catalog rating (choose another item to change)")
			send(contentsFields[11], 0x00CF, 1, 0)
		}
		if contentsGroup == "Adept powers" {
			if level := p.FixedAdeptRating(); level > 0 {
				set(contentsFields[11], strconv.Itoa(level))
				set(contentsLabels[11], "Catalog level (choose another power to change)")
				send(contentsFields[11], 0x00CF, 1, 0)
			}
			if p.CatalogID >= 4826 && p.CatalogID <= 4831 {
				set(contentsLabels[15], "Base skill name for Improved Ability")
			}
		}
		set(contentsFields[12], p.Source)
		if contentsGroup == "Cyberware" {
			set(contentsFields[12], p.Grade)
		}
		set(contentsFields[13], p.Modifiers)
		set(contentsFields[14], strconv.FormatFloat(p.EssenceCost, 'f', -1, 64))
		if contentsGroup == "Bioware" {
			set(contentsFields[12], p.BioQualityDisplay())
			set(contentsFields[14], "")
			if p.CatalogID == 4671 || p.CatalogID == 4672 {
				set(contentsLabels[13], "Adrenal pump active (yes/no; career only)")
				set(contentsFields[13], "no")
				if p.AdrenalActive {
					set(contentsFields[13], "yes")
				}
			}
			if p.BioIndex != nil {
				set(contentsFields[14], strconv.FormatFloat(*p.BioIndex, 'f', -1, 64))
			}
		}
		set(contentsFields[15], p.Notes)
		set(contentsFields[17], strconv.Itoa(p.Count()))
		if pointEntry && p.PointCost != nil {
			set(contentsFields[16], strconv.FormatFloat(*p.PointCost, 'f', -1, 64))
		} else if p.UnitCost != nil {
			set(contentsFields[16], strconv.Itoa(*p.UnitCost))
		}
		if contentsGroup == "Adept powers" {
			refreshAdeptAttributeCost()
		}
	}
	showImport := (contentsGroup == "Vehicles" && contentsImportType == "vehicle") || (contentsGroup == "Gear" && contentsImportType == "weapon")
	if showImport {
		set(contentsFields[109], "Authorize custom "+contentsImportType+" shop import")
	} else if contentsGroup == "Skills" {
		set(contentsFields[109], "Use Cannon Companion martial arts (optional)")
	}
	checked := uintptr(0)
	if selectedImportApproved {
		checked = BST_CHECKED
	}
	send(contentsFields[109], BM_SETCHECK, checked, 0)
	show = uintptr(0)
	if showImport || contentsGroup == "Skills" {
		show = SW_SHOW
	}
	procShow.Call(contentsFields[109], show)
}
func extraKnowledge(ch *srcapp.Character) int {
	if ch.BuildPoints != nil {
		return ch.BuildPoints.ExtraKnowledge
	}
	return 0
}
func skillSpendSummary(ch *srcapp.Character, preview bool) string {
	allocation := ch.SkillAllocation()
	active := fmt.Sprintf("Active %d/%d", allocation.Active, ch.SkillBudget())
	if ch.BuildPoints != nil {
		active = fmt.Sprintf("Active %d BP", allocation.Active)
	}
	if preview {
		active += " after Apply"
	}
	return fmt.Sprintf("%s  •  Knowledge %d/%d\r\nLanguages %d/%d (excess uses Knowledge)", active, allocation.Knowledge, allocation.KnowledgeBudget, allocation.Language, allocation.LanguageBudget)
}
func refreshSkillDraftCost() {
	if contentsGroup != "Skills" {
		return
	}
	if app.char.Career {
		set(contentsLabels[11], "Base rating (career increases use karma)")
		return
	}
	rating, err := strconv.Atoi(strings.TrimSpace(get(contentsFields[11])))
	skill := srcapp.Rated{
		Name: strings.TrimSpace(get(contentsFields[10])), Rating: rating,
		Category:        strings.TrimSpace(get(contentsFields[12])),
		Specialization:  strings.TrimSpace(get(contentsFields[13])),
		LinkedAttribute: strings.TrimSpace(get(contentsFields[14])),
		Maneuvers:       parseManeuverEntries(get(contentsFields[15])),
	}
	set(contentsFields[116], skillSpendSummary(app.char, false))
	if err != nil || rating < 1 || rating > 6 || skill.PurchasedRating() > 6 || skill.Name == "" {
		set(contentsLabels[11], "Base rating (enter a skill to see its point cost)")
		return
	}
	draft := *app.char
	draft.CannonMartialArts = send(contentsFields[109], BM_GETCHECK, 0, 0) == BST_CHECKED
	cost, ok := draft.SkillPointCost(skill)
	if !ok {
		set(contentsLabels[11], "Base rating (choose a linked attribute for its cost)")
		return
	}
	change := cost
	if contentsIndex >= 0 && contentsIndex < len(app.char.Skills) {
		if old, valid := app.char.SkillPointCost(app.char.Skills[contentsIndex]); valid && app.char.Skills[contentsIndex].Class() == skill.Class() {
			change -= old
		}
	}
	set(contentsLabels[11], fmt.Sprintf("Base rating  •  %d %s points (%+d change)", cost, skill.Class(), change))
	draft.Skills = append([]srcapp.Rated(nil), app.char.Skills...)
	if contentsIndex >= 0 && contentsIndex < len(draft.Skills) {
		draft.Skills[contentsIndex] = skill
	} else {
		draft.Skills = append(draft.Skills, skill)
	}
	set(contentsFields[116], skillSpendSummary(&draft, true))
}
func refreshAdeptAttributeCost() {
	if contentsIndex < 0 || contentsIndex >= len(app.char.AdeptPowers) {
		return
	}
	rating, err := strconv.Atoi(strings.TrimSpace(get(contentsFields[11])))
	if err != nil || rating < 0 || rating > 100 {
		return
	}
	if modifier, known := app.char.AdeptPowers[contentsIndex].PhysicalAdeptModifier(rating); known && get(contentsFields[13]) != modifier {
		set(contentsFields[13], modifier)
	}
	if cost, known := app.char.AdeptPowerCost(contentsIndex, rating); known {
		value := strconv.FormatFloat(cost, 'f', -1, 64)
		if get(contentsFields[16]) != value {
			set(contentsFields[16], value)
		}
	}
}

func contentsApply() error {
	if contentsGroup == "Detailed lifestyle" {
		return applyDetailedLifestyleContents()
	}
	if designGroup() {
		return applyDesignContents()
	}
	if contentsGroup == "Skill list" {
		list := app.skillList.Clone()
		linked := contentComboValue(115)
		if linked == "Choose attribute" {
			linked = ""
		}
		skill := srcapp.SkillDefinition{
			Name:            strings.TrimSpace(get(contentsFields[10])),
			Category:        contentComboValue(114),
			LinkedAttribute: linked,
			Group:           strings.TrimSpace(get(contentsFields[13])),
		}
		if contentsIndex < 0 {
			list.Skills = append(list.Skills, skill)
		} else {
			list.Skills[contentsIndex] = skill
		}
		if err := app.installSkillList(list, true); err != nil {
			return err
		}
		contentsRefresh()
		return nil
	}
	if contentsGroup == "Cyberdeck loadout" {
		return applyDeckContents()
	}
	if contentsGroup == "Initiative profiles" {
		return applyInitiativeContents()
	}
	if contentsGroup == "Implant network" {
		return applyImplantNetwork()
	}
	if contentsGroup == "Implant installation" {
		return applyImplantInstallation()
	}
	if contentsGroup == "Shapeshifter creation" {
		return applyShapeshifterContents()
	}
	if contentsGroup == "Ghoul creation" {
		var g *srcapp.GhoulCreation
		switch strings.ToLower(strings.TrimSpace(get(contentsFields[10]))) {
		case "none":
		case "ghoul":
			n, err := strconv.Atoi(strings.TrimSpace(get(contentsFields[11])))
			if err != nil {
				return fmt.Errorf("enter the actual third-stage test successes")
			}
			approved := strings.ToLower(strings.TrimSpace(get(contentsFields[12])))
			if approved != "yes" && approved != "no" {
				return fmt.Errorf("enter yes or no for GM permission")
			}
			g = &srcapp.GhoulCreation{Successes: n, GMAlternative: approved == "yes"}
			for _, name := range strings.Split(get(contentsFields[13]), ",") {
				name = strings.TrimSpace(name)
				if name != "" {
					g.Sacrifices = append(g.Sacrifices, name)
				}
			}
		default:
			return fmt.Errorf("choose Ghoul or None")
		}
		if err := app.char.ConfigureGhoul(g); err != nil {
			return err
		}
		app.dirty = true
		app.update()
		contentsRefresh()
		return nil
	}
	if contentsGroup == "Character" {
		numbers := map[int]int{}
		for _, id := range []int{11, 12, 13, 14, 16} {
			v, err := strconv.Atoi(strings.TrimSpace(get(contentsFields[id])))
			if err != nil || v < 0 || v > 1000000 {
				return fmt.Errorf("karma and point fields require nonnegative whole numbers")
			}
			numbers[id] = v
		}
		if app.char.BuildPoints == nil && numbers[16] > 0 {
			return fmt.Errorf("extra Knowledge points require Build Point creation")
		}
		app.char.RealName = get(contentsFields[10])
		app.char.Karma = numbers[11]
		app.char.KarmaPool = numbers[12]
		app.char.SpellPointsPurchased = numbers[13]
		app.char.SpellPointsSold = numbers[14]
		app.char.Notes = get(contentsFields[15])
		app.char.Tradition = get(contentsFields[17])
		if app.char.BuildPoints != nil {
			app.char.BuildPoints.ExtraKnowledge = numbers[16]
		}
		app.dirty = true
		app.update()
		contentsRefresh()
		return nil
	}

	name := strings.TrimSpace(get(contentsFields[10]))
	isArea := contentsGroup == "Skills" && contentsAreaEntry
	if _, recognized := srcapp.AreaKnowledgePlace(name); contentsGroup == "Skills" && recognized {
		isArea = true
	}
	if isArea {
		canonical, err := srcapp.AreaKnowledgeName(name)
		if err != nil {
			return err
		}
		if contentsAreaEntry || contentsIndex < 0 {
			name = canonical
		}
		for index, existing := range app.char.Skills {
			if index == contentsIndex {
				continue
			}
			oldArea, ok := srcapp.AreaKnowledgePlace(existing.Name)
			newArea, _ := srcapp.AreaKnowledgePlace(canonical)
			if ok && strings.EqualFold(oldArea, newArea) {
				return fmt.Errorf("Area Knowledge for %s is already on this character", newArea)
			}
		}
	}
	if name == "" {
		return fmt.Errorf("enter a name")
	}
	rating, err := strconv.Atoi(strings.TrimSpace(get(contentsFields[11])))
	if err != nil || rating < 0 || rating > 100 {
		return fmt.Errorf("enter a rating from 0 to 100")
	}
	if contentsGroup == "Skills" {
		category := strings.TrimSpace(get(contentsFields[12]))
		linked := strings.TrimSpace(get(contentsFields[14]))
		if isArea {
			category = "Knowledge"
			linked = "Intelligence"
		}
		switch category {
		case "Active", "Knowledge", "Language", "Literacy":
		default:
			return fmt.Errorf("choose Active, Knowledge or Language")
		}
		martialRules := send(contentsFields[109], BM_GETCHECK, 0, 0) == BST_CHECKED
		s := srcapp.Rated{Name: name, Rating: rating, Category: category, Specialization: strings.TrimSpace(get(contentsFields[13])), LinkedAttribute: linked}
		if martialRules {
			s.Maneuvers = parseManeuverEntries(get(contentsFields[15]))
			if err := srcapp.ValidateMartialArtsSkill(s, !app.char.Career); err != nil {
				return err
			}
		}
		if app.char.Career && contentsIndex >= 0 && !sameManeuvers(s.Maneuvers, app.char.Skills[contentsIndex].Maneuvers) {
			return fmt.Errorf("learn a maneuver with the 2 Karma button")
		}
		if s.Rating < 1 || (!app.char.Career && s.PurchasedRating() > 6) {
			return fmt.Errorf("creation rating must be 1–6; a specialized base must be 1–5")
		}
		if s.Class() == "Active" && s.Link() == "" {
			return fmt.Errorf("enter the linked attribute for this custom skill")
		}
		if s.LinkedAttribute != "" {
			valid := s.LinkedAttribute == "Reaction"
			for _, a := range attrs {
				valid = valid || a == s.LinkedAttribute
			}
			if s.Class() != "Active" && s.LinkedAttribute != "Intelligence" {
				return fmt.Errorf("Knowledge and Language skills link to Intelligence")
			}
			if !valid {
				return fmt.Errorf("linked attribute must be Body, Quickness, Strength, Charisma, Intelligence, Willpower or Reaction")
			}
		}
		if app.char.Career && contentsIndex >= 0 && app.char.Skills[contentsIndex].Specialization != s.Specialization {
			return fmt.Errorf("use Learn / raise specialization to add a specialization during play")
		}
		if contentsIndex >= 0 && app.char.Skills[contentsIndex].Specialization == s.Specialization {
			s.SpecializationValue = app.char.Skills[contentsIndex].SpecializationValue
			s.AdditionalSpecializations = app.char.Skills[contentsIndex].AdditionalSpecializations
		}
		if contentsIndex < 0 && app.char.Career {
			if s.Rating != 1 || s.Specialization != "" {
				return fmt.Errorf("learn a new skill at rating 1, then advance it with karma")
			}
			if app.char.Karma < 1 {
				return fmt.Errorf("learning a new skill costs 1 karma")
			}
			app.char.Karma--
			app.char.Advancements = append(app.char.Advancements, srcapp.Advancement{Kind: "Skill", Name: s.Name, From: 0, To: 1, Karma: 1})
		}
		if contentsIndex < 0 {
			app.char.Skills = append(app.char.Skills, s)
		} else {
			app.char.Skills[contentsIndex] = s
		}
		app.char.CannonMartialArts = martialRules
	} else {
		list := app.char.Possessions(contentsGroup)
		p := srcapp.Possession{}
		if contentsIndex >= 0 {
			p = (*list)[contentsIndex]
			if p.WeaponDesign != nil || p.VehicleDesign != nil {
				return fmt.Errorf("edit this construction in the Weapon designer or Vehicle designer")
			}
			if p.DetailedLifestyle != nil {
				return fmt.Errorf("edit this purchase in Detailed lifestyle")
			}
		}
		essenceText := strings.TrimSpace(get(contentsFields[14]))
		if contentsGroup == "Bioware" && essenceText == "" {
			essenceText = "0"
		}
		essence, err := strconv.ParseFloat(essenceText, 64)
		if err != nil || math.IsNaN(essence) || math.IsInf(essence, 0) || essence < 0 || essence > 100 {
			return fmt.Errorf("enter a nonnegative Essence cost")
		}
		quantity, err := strconv.Atoi(strings.TrimSpace(get(contentsFields[17])))
		if err != nil || quantity < 1 || quantity > 1000000 {
			return fmt.Errorf("quantity must be 1–1,000,000")
		}
		p.UnitCost = nil
		p.PointCost = nil
		if price := strings.TrimSpace(get(contentsFields[16])); price != "" {
			if contentsGroup == "Adept powers" || contentsGroup == "Edges / Flaws" {
				value, err := strconv.ParseFloat(price, 64)
				if err != nil || math.IsNaN(value) || math.IsInf(value, 0) || value < -1000000 || value > 1000000 {
					return fmt.Errorf("enter a valid point cost")
				}
				p.PointCost = &value
			} else {
				value, err := strconv.Atoi(price)
				if err != nil || value < 0 || value > 1000000000 {
					return fmt.Errorf("enter a nonnegative whole-number unit price")
				}
				p.UnitCost = &value
			}
		}

		p.Name = name
		p.Rating = rating
		if contentsGroup == "Adept powers" && contentsIndex >= 0 {
			if cost, known := app.char.AdeptPowerCost(contentsIndex, rating); known {
				if rating < 1 {
					return fmt.Errorf("Adept power requires at least one level")
				}
				p.PointCost = &cost
			}
		}
		if contentsGroup == "Cyberware" {
			p.Grade = strings.TrimSpace(get(contentsFields[12]))
			if _, _, valid := p.CyberGrade(); !valid {
				return fmt.Errorf("use Basic, Alpha, Beta, Delta, or Used Basic/Alpha/Beta")
			}
		} else if contentsGroup == "Bioware" {
			p.BioQuality = strings.TrimSpace(get(contentsFields[12]))
			p.BioQuality = p.BioQualityDisplay()
			if _, _, valid := p.BiowareQualityFactors(); !valid {
				return fmt.Errorf("quality unavailable for this implant; use Catalog or an applicable Basic, Cultured, Used")
			}
		} else {
			p.Source = get(contentsFields[12])
		}
		if contentsGroup == "Bioware" && (p.CatalogID == 4671 || p.CatalogID == 4672) {
			v := strings.ToLower(strings.TrimSpace(get(contentsFields[13])))
			if v != "yes" && v != "no" && v != "" {
				return fmt.Errorf("enter yes or no for adrenal activation")
			}
			if v == "yes" && !app.char.Career {
				return fmt.Errorf("adrenal activation requires career mode")
			}
			p.AdrenalActive = v == "yes"
		} else {
			p.Modifiers = get(contentsFields[13])
		}
		if contentsGroup == "Bioware" {
			p.BioIndex = nil
			if strings.TrimSpace(get(contentsFields[14])) != "" {
				p.BioIndex = &essence
			}
		} else {
			p.EssenceCost = essence
			p.EssenceUnresolved = false
		}
		p.Notes = get(contentsFields[15])
		p.Quantity = quantity
		if contentsGroup == "Adept powers" {
			if p.NormalizePhysicalAdeptPower() && rating < 1 {
				return fmt.Errorf("Adept power requires at least one level")
			}
		}
		if contentsImportType != "" {
			if err := p.AuthorizeCustomShopImport(contentsImportType, send(contentsFields[109], BM_GETCHECK, 0, 0) == BST_CHECKED); err != nil {
				return err
			}
		}
		if contentsIndex < 0 {
			*list = append(*list, p)
			if contentsGroup == "Cyberware" && app.char.LegacyEssence != nil {
				value := *app.char.LegacyEssence - p.ChargedEssence()
				app.char.LegacyEssence = &value
			}
		} else {
			if err := app.char.ReplacePossession(contentsGroup, contentsIndex, &p); err != nil {
				return err
			}
		}
	}
	app.dirty = true
	app.update()
	contentsImportType = ""
	contentsRefresh()
	return nil
}
func contentsMayDiscard(hwnd uintptr) bool {
	if !contentsDirty {
		return true
	}
	result, _, _ := procMessage.Call(hwnd, uintptr(unsafe.Pointer(ptr("Discard unapplied entry edits?"))), uintptr(unsafe.Pointer(ptr("Character entries"))), MB_YESNOCANCEL|MB_ICONWARNING)
	return result == IDYES
}
func contentsProc(hwnd uintptr, ev uint32, wp, lp uintptr) uintptr {
	if viewportMessage(hwnd, ev, wp, lp) {
		return 0
	}
	switch ev {
	case WM_CREATE:
		initUIStyle()
		contentsFields = map[int]uintptr{}
		contentsLabels = map[int]uintptr{}
		contentsGroup = "Skills"
		contentsIndex = -1
		contentsImportType = ""
		contentsAreaEntry = false
		group := contentCtl(hwnd, "COMBOBOX", "", CBS_DROPDOWNLIST|WS_TABSTOP|WS_VSCROLL, 15, 15, 230, 300, 1)
		for _, s := range editorGroups() {
			send(group, CB_ADDSTRING, 0, uintptr(unsafe.Pointer(ptr(s))))
		}
		send(group, CB_SETCURSEL, 0, 0)
		contentCtl(hwnd, "LISTBOX", "", WS_BORDER|WS_VSCROLL|WS_TABSTOP|LBS_NOTIFY|0x00100000, 15, 55, 230, 440, 2) // WS_HSCROLL
		for id := 10; id <= 17; id++ {
			x := 265
			y := 15 + (id-10)*57
			w := 455
			if id == 17 {
				x = 540
				y = 414
				w = 180
			}
			if id == 16 {
				y = 414
				w = 255
			}
			if id == 15 {
				y = 300
			}
			contentsLabels[id] = contentCtl(hwnd, "STATIC", "", 0, x, y, w, 20, 0)
			style := uint32(WS_BORDER | WS_TABSTOP | ES_AUTOHSCROLL)
			height := 25
			if id == 15 {
				style = WS_BORDER | WS_TABSTOP | WS_VSCROLL | ES_MULTILINE | ES_AUTOVSCROLL
				height = 80
			}
			contentCtl(hwnd, "EDIT", "", style, x, y+21, w, height, id)
			if id == 10 || id == 11 {
				contentCtl(hwnd, "COMBOBOX", "", CBS_DROPDOWNLIST|WS_TABSTOP|WS_VSCROLL, x, y+21, w, 240, 104+id)
			}
		}
		for i, label := range []string{"New entry", "Apply", "Remove", "Close"} {
			contentCtl(hwnd, "BUTTON", label, WS_TABSTOP, 15+i*180, 520, 165, 32, 100+i)
		}
		contentCtl(hwnd, "BUTTON", "Raise skill (karma)", WS_TABSTOP, 265, 475, 210, 30, 104)
		contentCtl(hwnd, "BUTTON", "Learn / raise specialization", WS_TABSTOP, 490, 475, 230, 30, 105)
		contentCtl(hwnd, "BUTTON", "Learn maneuver (2 Karma)", WS_TABSTOP, 490, 475, 230, 30, 119)
		contentCtl(hwnd, "BUTTON", "Construction options…", WS_TABSTOP, 265, 475, 210, 30, 106)
		contentCtl(hwnd, "BUTTON", "Import skill list…", WS_TABSTOP, 265, 562, 210, 30, 107)
		contentCtl(hwnd, "BUTTON", "Export JSON…", WS_TABSTOP, 490, 562, 230, 30, 108)
		contentCtl(hwnd, "BUTTON", "Export CSV…", WS_TABSTOP, 730, 562, 200, 30, 113)
		contentCtl(hwnd, "BUTTON", "", BS_AUTOCHECKBOX|WS_TABSTOP, 265, 475, 455, 28, 109)
		contentCtl(hwnd, "BUTTON", "Book frames and options…", WS_TABSTOP, 265, 515, 250, 28, 120)
		mode := contentCtl(hwnd, "COMBOBOX", "", CBS_DROPDOWNLIST|WS_TABSTOP|WS_VSCROLL, 490, 602, 230, 100, 111)
		for _, label := range []string{"Bundled skills", "Bundled + custom", "Custom list only"} {
			send(mode, CB_ADDSTRING, 0, uintptr(unsafe.Pointer(ptr(label))))
		}
		for _, spec := range []struct {
			id      int
			options []string
		}{
			{114, []string{"Active", "Knowledge", "Language"}},
			{115, []string{"Choose attribute", "Body", "Quickness", "Strength", "Charisma", "Intelligence", "Willpower", "Reaction"}},
		} {
			control := contentsFields[spec.id]
			for _, option := range spec.options {
				send(control, CB_ADDSTRING, 0, uintptr(unsafe.Pointer(ptr(option))))
			}
		}
		contentCtl(hwnd, "STATIC", "", 0, 265, 603, 210, 25, 112)
		contentCtl(hwnd, "STATIC", "", 0, 18, 603, 230, 46, 116)
		contentCtl(hwnd, "BUTTON", "▲", WS_TABSTOP, 0, 0, 20, 14, 117)
		contentCtl(hwnd, "BUTTON", "▼", WS_TABSTOP, 0, 0, 20, 13, 118)
		contentsFields[200] = hwnd
		contentsRefresh()
		return 0
	case 0x002b:
		if drawModernButton(hwnd, lp) {
			return 1
		}
	case 0x0133, 0x0134:
		return styleEditColor(wp)
	case 0x0138:
		return styleStatic(wp, lp, lp == contentsFields[15] || lp == contentsFields[10] || lp == contentsFields[14])
	case 0x0024:
		applyResizeLimits(hwnd, lp)
		return 0
	case 0x0005:
		if wp != 1 && contentsFields[200] == hwnd {
			layoutContentFields()
		}
		return 0
	case WM_COMMAND:
		id := int(wp & 0xffff)
		notification := int(wp >> 16 & 0xffff)
		if contentsGroup == "Skill list" && !contentsLoading && notification == CBN_SELCHANGE && (id == 114 || id == 115) {
			contentsDirty = true
			if id == 114 {
				active := contentComboValue(114) == "Active"
				if active {
					selectContentCombo(115, "Choose attribute")
				} else {
					selectContentCombo(115, "Intelligence")
				}
				user32.NewProc("EnableWindow").Call(contentsFields[115], boolToUintptr(active))
			}
			return 0
		}
		if !contentsLoading && notification == EN_CHANGE && id >= 10 && id <= 17 {
			contentsDirty = true
			if contentsGroup == "Adept powers" && id == 11 {
				refreshAdeptAttributeCost()
			}
			if contentsGroup == "Detailed lifestyle" {
				previewDetailedLifestyleContents()
			}
			if designGroup() {
				previewDesignContents()
			}
			if contentsGroup == "Skills" && (id == 10 || id == 12 || id == 14) {
				skill := srcapp.Rated{Name: strings.TrimSpace(get(contentsFields[10])), Category: strings.TrimSpace(get(contentsFields[12])), LinkedAttribute: strings.TrimSpace(get(contentsFields[14]))}
				set(contentsLabels[14], "Linked attribute: "+app.char.SkillLinkDisplay(skill)+" (blank = catalog)")
			}
			if contentsGroup == "Skills" {
				refreshSkillDraftCost()
			}
		}
		if !contentsLoading && id == 109 && notification == 0 { // BN_CLICKED
			contentsDirty = true
			if designGroup() {
				previewDesignContents()
			}
			if contentsGroup == "Skills" {
				show := uintptr(0)
				if send(contentsFields[109], BM_GETCHECK, 0, 0) == BST_CHECKED {
					show = SW_SHOW
				}
				procShow.Call(contentsFields[15], show)
				procShow.Call(contentsLabels[15], show)
				refreshSkillDraftCost()
			}
		}
		if contentsGroup == "Skill list" && id == 111 && notification == CBN_SELCHANGE && !contentsLoading {
			if contentsMayDiscard(hwnd) {
				list := app.skillList.Clone()
				selected := send(contentsFields[111], CB_GETCURSEL, 0, 0)
				if selected > 2 {
					return 0
				}
				list.Mode = []string{"bundled", "extend", "replace"}[selected]
				if err := app.installSkillList(list, true); err != nil {
					msgbox(err.Error(), MB_ICONWARNING)
				}
				contentsRefresh()
			} else {
				send(contentsFields[111], CB_SETCURSEL, map[string]uintptr{"bundled": 0, "extend": 1, "replace": 2}[app.skillList.Mode], 0)
			}
			return 0
		}
		if id == 1 && notification == CBN_SELCHANGE {
			if contentsMayDiscard(hwnd) {
				contentsGroup = contentComboValue(1)
				contentsImportType = ""
				contentsAreaEntry = false
				contentsRefresh()
			} else {
				for i, g := range editorGroups() {
					if g == contentsGroup {
						send(contentsFields[1], CB_SETCURSEL, uintptr(i), 0)
					}
				}
			}
		}
		if id == 2 && notification == 1 {
			if contentsMayDiscard(hwnd) {
				i := send(contentsFields[2], LB_GETCURSEL, 0, 0)
				if !invalidSelection(i) {
					contentsIndex = int(i)
					contentsImportType = ""
					contentsAreaEntry = false
					contentsLoad()
				}
			} else {
				send(contentsFields[2], 0x0186, uintptr(contentsIndex), 0)
			}
		}
		switch id {
		case 120:
			if designGroup() {
				showDesignHelp()
			}
		case 119:
			if contentsGroup == "Skills" && contentsIndex >= 0 && app.char.Career {
				old := app.char.Skills[contentsIndex]
				entered := parseManeuverEntries(get(contentsFields[15]))
				if len(entered) != len(old.Maneuvers)+1 || !sameManeuvers(entered[:len(old.Maneuvers)], old.Maneuvers) {
					msgbox("Append one book-listed maneuver after the current maneuvers.", MB_ICONWARNING)
					return 0
				}
				if err := app.char.LearnMartialManeuver(contentsIndex, entered[len(entered)-1]); err != nil {
					msgbox(err.Error(), MB_ICONWARNING)
				} else {
					app.dirty = true
					app.update()
					contentsRefresh()
				}
			}
		case 117, 118:
			if contentsGroup == "Skills" && !app.char.Career && notification == 0 {
				delta := 1
				if id == 118 {
					delta = -1
				}
				stepRating(contentsFields[11], delta, 1, 6)
			}
		case 107:
			if contentsGroup == "Skill list" && contentsMayDiscard(hwnd) {
				path := pickFile(false, "Skill lists (*.json;*.csv)\x00*.json;*.csv\x00\x00", "")
				if path != "" {
					list, err := srcapp.LoadSkillList(path)
					if err == nil {
						err = app.installSkillList(list, true)
					}
					if err != nil {
						msgbox("Could not import skill list: "+err.Error(), MB_ICONWARNING)
					} else {
						contentsRefresh()
					}
				}
			}
		case 108:
			if contentsGroup == "Skill list" && contentsMayDiscard(hwnd) {
				path := pickFile(true, "Skill list JSON (*.json)\x00*.json\x00\x00", "json")
				if path != "" {
					if err := srcapp.SaveSkillList(path, app.skillList); err != nil {
						msgbox("Could not export skill list: "+err.Error(), MB_ICONWARNING)
					}
				}
			}
		case 113:
			if contentsGroup == "Skill list" && contentsMayDiscard(hwnd) {
				path := pickFile(true, "Skill list CSV (*.csv)\x00*.csv\x00\x00", "csv")
				if path != "" {
					if err := srcapp.SaveSkillList(path, app.skillList); err != nil {
						msgbox("Could not export skill list: "+err.Error(), MB_ICONWARNING)
					}
				}
			}
		case 106:
			if contentsGroup == "Cyberdeck loadout" {
				openQuoteEditor(hwnd)
			}
		case 104, 105:
			if contentsGroup == "Attributes" && id == 104 && contentsIndex >= 0 && contentsIndex < len(attrs) {
				if err := app.char.AdvanceAttribute(attrs[contentsIndex]); err != nil {
					msgbox(err.Error(), MB_ICONWARNING)
				} else {
					app.populate()
					app.dirty = true
					contentsRefresh()
				}
				return 0
			}
			if contentsGroup == "Skills" && (!contentsDirty || id == 105) {
				var err error
				if id == 105 {
					if contentsIndex >= 0 && contentsIndex < len(app.char.Skills) {
						selected := app.char.Skills[contentsIndex]
						if get(contentsFields[10]) != selected.Name || get(contentsFields[11]) != strconv.Itoa(selected.Rating) || get(contentsFields[12]) != selected.Class() || get(contentsFields[14]) != selected.LinkedAttribute {
							msgbox("Apply other skill edits before buying a specialization.", MB_ICONWARNING)
							return 0
						}
					}
					err = app.char.LearnOrAdvanceSpecialization(contentsIndex, get(contentsFields[13]))
				} else {
					err = app.char.AdvanceSkill(contentsIndex, false)
				}
				if err != nil {
					msgbox(err.Error(), MB_ICONWARNING)
				} else {
					app.dirty = true
					app.update()
					contentsRefresh()
				}
			} else {
				msgbox("Select a saved skill entry before advancing it.", MB_ICONWARNING)
			}
		case 100:
			if contentsGroup == "Character" {
				if contentsDirty {
					msgbox("Apply character edits before beginning career mode.", MB_ICONWARNING)
					return 0
				}
				if err := app.char.BeginCareer(); err != nil {
					msgbox(err.Error(), MB_ICONWARNING)
				} else {
					app.dirty = true
					app.update()
				}
				return 0
			}
			if contentsMayDiscard(hwnd) {
				contentsIndex = -1
				contentsLoad()
			}
		case 101:
			if err := contentsApply(); err != nil {
				procMessage.Call(hwnd, uintptr(unsafe.Pointer(ptr(err.Error()))), uintptr(unsafe.Pointer(ptr("Character entry"))), MB_ICONWARNING)
			}
		case 102:
			if contentsGroup != "Character" && contentsGroup != "Implant installation" && contentsGroup != "Implant network" && contentsIndex >= 0 && contentsMayDiscard(hwnd) {
				if designGroup() {
					if err := removeDesignContents(); err != nil {
						msgbox(err.Error(), MB_ICONWARNING)
						return 0
					}
				} else if contentsGroup == "Detailed lifestyle" {
					app.char.ReplacePossession("Lifestyles", contentsIndex, nil)
				} else if contentsGroup == "Skills" {
					app.char.Skills = append(app.char.Skills[:contentsIndex], app.char.Skills[contentsIndex+1:]...)
				} else if contentsGroup == "Skill list" {
					list := app.skillList.Clone()
					list.Skills = append(list.Skills[:contentsIndex], list.Skills[contentsIndex+1:]...)
					if err := app.installSkillList(list, true); err != nil {
						msgbox(err.Error(), MB_ICONWARNING)
						return 0
					}
					contentsRefresh()
					return 0
				} else {
					app.char.ReplacePossession(contentsGroup, contentsIndex, nil)
				}
				app.dirty = true
				app.update()
				contentsRefresh()
			}
		case 103:
			if contentsMayDiscard(hwnd) {
				procDestroy.Call(hwnd)
			}
		}
		return 0
	case WM_CLOSE:
		if contentsMayDiscard(hwnd) {
			procDestroy.Call(hwnd)
		}
		return 0
	case WM_DESTROY:
		delete(windowViewports, hwnd)
		contentsWindow = 0
		contentsFields[200] = 0
		user32.NewProc("EnableWindow").Call(window, 1)
		user32.NewProc("SetForegroundWindow").Call(window)
		return 0
	}
	r, _, _ := procDef.Call(hwnd, uintptr(ev), wp, lp)
	return r
}
