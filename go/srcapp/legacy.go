package srcapp

import (
	"fmt"
	"math"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
)

var iniKvp = regexp.MustCompile(`^([^=]+)=(.*)$`)
var attrNum = regexp.MustCompile(`^[+-]?\d+`)
var skillNum = regexp.MustCompile(`\[(\d+)(?:/(\d+))?\]`)
var legacySkillAttribute = regexp.MustCompile(`\((BOD|QCK|STR|CHA|INT|WIL|REA|KNO|LAN|RW)\)`)
var legacyQuantity = regexp.MustCompile(`^\[(\d+(?:\.\d+)?)\]\s*`)

// ReadLegacy uses the NSRCG 3.6x .sr3 files from the user-owned 2005 installation.
// Preserve the original text losslessly, including unrecognized sections.
func ReadLegacy(filename string) (*Character, error) {
	b, e := os.ReadFile(filename)
	if e != nil {
		return nil, e
	}
	return ParseLegacy(string(b))
}
func ParseLegacy(text string) (*Character, error) {
	c := NewCharacter()
	c.LegacyText = text
	c.LegacyBytes = []byte(text)
	sec := ""
	m := map[string]map[string]string{}
	for _, l := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, ";") {
			continue
		}
		if strings.HasPrefix(l, "[") && strings.HasSuffix(l, "]") {
			sec = strings.Trim(l, "[]")
			if m[sec] == nil {
				m[sec] = map[string]string{}
			}
			continue
		}
		mm := iniKvp.FindStringSubmatch(l)
		if len(mm) == 3 && sec != "" {
			m[sec][strings.TrimSpace(mm[1])] = strings.TrimSpace(mm[2])
		}
	}
	if _, ok := m["General"]; !ok {
		return nil, fmt.Errorf("not a recognized NSRCG .sr3 character file")
	}
	g := m["General"]
	c.Name = decUnderscore(g["CharName"])
	friendly := map[string]string{"archCovertOpsSpec": "Covert Operations Specialist", "archTheFace": "The Face", "archTheInvestigator": "The Investigator", "archWeaponsSpec": "Weapons Specialist"}
	if name, ok := friendly[c.Name]; ok {
		c.Name = name
	}
	c.RealName = decUnderscore(g["RealName"])
	c.Race = m["Race"]["RaceName"]
	if _, ok := raceMods[c.Race]; !ok {
		c.Race = "Human"
		c.LegacyWarnings = append(c.LegacyWarnings, "unrecognized race in original")
	}
	if flag := strings.ToLower(strings.TrimSpace(m["Race"]["chkAlbino"])); flag == "true" || flag == "1" || flag == "-1" {
		c.Albino = true
		c.LegacyWarnings = append(c.LegacyWarnings, "Albino setting imported; choose its required free Flaw (original AlbinoSel: "+m["Race"]["AlbinoSel"]+")")
	}
	for _, k := range attributeKeys {
		val := strings.Split(m["Attributes"][k], "|")[0]
		if n, e := strconv.Atoi(strings.TrimSpace(val)); e == nil {
			c.Attributes[k] = n
		}
	}
	for _, k := range sortedKeys(m["Edges"], "Edge") {
		if _, err := strconv.Atoi(strings.TrimPrefix(k, "Edge")); err != nil {
			continue
		}
		fields := strings.Split(m["Edges"][k], "~")
		if len(fields) < 2 || strings.TrimSpace(fields[0]) == "" {
			continue
		}
		p := Possession{Name: strings.Join(strings.Fields(decUnderscore(fields[0])), " "), Kind: "edges_flaws", Raw: m["Edges"][k]}
		if n, err := strconv.ParseFloat(strings.TrimSpace(fields[1]), 64); err == nil {
			p.PointCost = &n
		}
		if len(fields) > 2 {
			p.Source = strings.TrimSpace(fields[2])
		}
		if match, ok := legacyCatalogueMatch(p); ok {
			p.CatalogID = match.ID
		}
		c.EdgesFlaws = append(c.EdgesFlaws, p)
	}
	// NSRCG includes the Bonus Attribute Point Edge in the first attribute
	// number. RunnerForge applies that Edge separately as a derived bonus.
	for _, attribute := range attributeKeys {
		if c.bonusAttributePoint(attribute) > 0 && c.Attributes[attribute] > 1 {
			c.Attributes[attribute]--
		}
	}
	// Priority1 through Priority5 are A through E. Each value identifies the
	// category: 1 Race, 2 Magic, 3 Attributes, 4 Skills, 5 Resources.
	switch strings.ToLower(strings.TrimSpace(m["System"]["Generator"])) {
	case "points":
		budget := ParseLeadingInt(m["PointSys"]["MaxPoints"])
		resources := ParseLeadingInt(m["PointSys"]["MaxMoney"])
		if budget > 0 && resources > 0 {
			choice := "Mundane"
			if ParseLeadingInt(m["PointSys"]["chkMagic"]) != 0 {
				choice = legacyMagicChoice(m["Magic"]["MageType"])
				if choice == "" {
					c.LegacyWarnings = append(c.LegacyWarnings, "Build Point magic type requires review")
				}
			}
			c.BuildPoints = &BuildPointAllocation{Budget: budget, Resources: resources, Magic: choice}
		} else {
			c.LegacyWarnings = append(c.LegacyWarnings, "Build Point budget or resources could not be read")
		}
	case "priority":
		if p, ok := legacyPriorities(m["Priorities"]); ok {
			c.Priority = p
			if choice := legacyMagicChoice(m["Magic"]["MageType"]); choice != "" {
				if choice == "Full Magician" && p["Magic"] == "B" {
					choice = "Aspected Magician"
				}
				c.MagicType = choice
			}
		} else {
			c.LegacyWarnings = append(c.LegacyWarnings, "Priority assignments could not be read; creation budgets require review")
		}
	default:
		c.LegacyWarnings = append(c.LegacyWarnings, "Creation method could not be read; budgets require review")
	}
	if v := strings.Split(m["Attributes"]["Essence"], "|"); len(v) > 0 {
		tail := v[len(v)-1]
		if n, e := strconv.ParseFloat(tail, 64); e == nil {
			c.LegacyEssence = &n
		}
	}
	if v := strings.Split(m["Attributes"]["Magic"], "|"); len(v) > 0 {
		tail := v[len(v)-1]
		if n, e := strconv.Atoi(tail); e == nil {
			c.LegacyMagic = &n
		}
	}
	if strings.EqualFold(m["System"]["Finalize"], "True") || ParseLeadingInt(m["Karma"]["TotalKarma"]) > 0 {
		c.Career = true
	}
	importLegacyMagic(c, m["Magic"])
	for _, k := range sortedKeys(m["Skills"], "Skill") {
		val := m["Skills"][k]
		if !strings.HasPrefix(k, "Skill") {
			continue
		}
		fields := strings.SplitN(val, "~", 2)
		name := strings.Join(strings.Fields(decUnderscore(fields[0])), " ")
		rating := 0
		if len(fields) > 1 {
			sm := skillNum.FindStringSubmatch(fields[1])
			if len(sm) >= 2 {
				rating, _ = strconv.Atoi(sm[1])
			}
		}
		if rating == 0 {
			continue
		}
		group := "Active"
		if strings.Contains(name, "(KNO)") {
			group = "Knowledge"
		}
		if strings.Contains(name, "(LAN)") {
			group = "Language"
		}
		if strings.Contains(name, "(RW)") {
			group = "Literacy"
		}
		skill := Rated{Rating: rating, Category: group}
		if at := legacySkillAttribute.FindStringSubmatch(name); len(at) == 2 {
			skill.LinkedAttribute = map[string]string{"BOD": "Body", "QCK": "Quickness", "STR": "Strength", "CHA": "Charisma", "INT": "Intelligence", "WIL": "Willpower", "REA": "Reaction"}[at[1]]
		}
		name = legacySkillAttribute.ReplaceAllString(name, "")
		if base, spec, found := strings.Cut(name, "/"); found {
			name, skill.Specialization = strings.TrimSpace(base), strings.TrimSpace(spec)
			if len(fields) > 1 {
				if values := skillNum.FindStringSubmatch(fields[1]); len(values) == 3 && values[2] != "" {
					if n, err := strconv.Atoi(values[2]); err == nil {
						skill.SpecializationValue = &n
					}
				}
			}
		}
		skill.Name = strings.TrimSpace(name)
		c.Skills = append(c.Skills, skill)
	}
	for _, k := range sortedKeys(m["Gear"], "Gear") {
		val := m["Gear"][k]
		if !strings.HasPrefix(k, "Gear") || k == "Gear" {
			continue
		}
		piece := strings.SplitN(val, "~", 2)
		name := strings.TrimPrefix(decUnderscore(piece[0]), "X:")
		name = strings.Join(strings.Fields(name), " ")
		if len(piece) < 2 {
			c.Gear = append(c.Gear, Possession{Name: name, Kind: "gear", Raw: val})
			continue
		}
		values := strings.Split(piece[1], "|")
		code := strings.TrimSpace(values[0])
		if code == "26" { // NSRCG display separator, not an owned item.
			continue
		}
		p := Possession{Name: name, Kind: "gear", Raw: val}
		p.UnitCost = legacyGearPrice(values)
		p.Source = legacyBookPage(values)
		if match, ok := legacyCatalogueMatch(p); ok {
			p.CatalogID = match.ID
		}
		legacyStack(&p)
		c.Gear = append(c.Gear, p)
	}
	for _, k := range sortedKeys(m["Cyberware"], "Cyber") {
		val := m["Cyberware"][k]
		if !strings.HasPrefix(k, "Cyber") || k == "SensitiveSystem" {
			continue
		}
		piece := strings.SplitN(val, "~", 2)
		name := strings.Join(strings.Fields(decUnderscore(piece[0])), " ")
		p := Possession{Name: name, Kind: "cyberware", Raw: val}
		if len(piece) > 1 {
			f := strings.Split(piece[1], "~")
			if len(f) > 0 {
				p.EssenceCost, _ = strconv.ParseFloat(f[0], 64)
			}
			p.UnitCost = legacyPrice(f, 1)
			if len(f) > 2 {
				p.Source = strings.TrimSpace(f[2])
			}
			if len(f) > 3 {
				p.Modifiers = f[3]
			}
		}
		if match, ok := legacyCatalogueMatch(p); ok {
			p.CatalogID = match.ID
		}
		if level := p.FixedMuscleRating(); level > 0 {
			p.Rating = level
		}
		c.Cyberware = append(c.Cyberware, p)
	}
	for _, k := range sortedKeys(m["Bioware"], "Bio") {
		if _, err := strconv.Atoi(strings.TrimPrefix(k, "Bio")); err != nil {
			continue
		}
		val := m["Bioware"][k]
		fields := strings.Split(val, "~")
		p := Possession{Name: strings.Join(strings.Fields(decUnderscore(fields[0])), " "), Kind: "bioware", Raw: val}
		if len(fields) > 1 {
			if n, err := strconv.ParseFloat(strings.TrimSpace(fields[1]), 64); err == nil && n >= 0 {
				p.BioIndex = &n
			}
		}
		p.UnitCost = legacyPrice(fields, 2)
		if len(fields) > 3 {
			p.Source = strings.TrimSpace(fields[3])
		}
		if match, ok := legacyCatalogueMatch(p); ok {
			p.CatalogID = match.ID
		}
		if level := p.FixedMuscleRating(); level > 0 {
			p.Rating = level
		}
		c.Bioware = append(c.Bioware, p)
	}
	// NSRCG stores vehicles and their installed modifications together in the
	// misspelled [Vech] section. Retain the purchase total on the vehicle and
	// describe each attached modification. Independent rigger gear stays Gear.
	vehicleIndex := -1
	for _, k := range sortedKeys(m["Vech"], "Vech") {
		if _, err := strconv.Atoi(strings.TrimPrefix(k, "Vech")); err != nil {
			continue
		}
		val := m["Vech"][k]
		parts := strings.SplitN(val, "~", 2)
		if len(parts) < 2 {
			continue
		}
		name := strings.Join(strings.Fields(decUnderscore(parts[0])), " ")
		fields := strings.Split(parts[1], "|")
		code := strings.TrimSpace(fields[0])
		p := Possession{Name: name, Kind: "gear", Raw: val, Source: legacyBookPage(fields), Notes: "Imported from NSRCG vehicle equipment section."}
		switch code {
		case "24":
			p.Kind = "vehicles"
			p.Notes = "Imported vehicle; saved modifications are listed below."
			p.UnitCost = legacyPrice(fields, 8)
			if match, ok := legacyCatalogueMatch(p); ok {
				p.CatalogID = match.ID
			}
			c.Vehicles = append(c.Vehicles, p)
			vehicleIndex = len(c.Vehicles) - 1
			continue
		case "23":
			p.UnitCost = legacyPrice(fields, 1)
			if vehicleIndex >= 0 && p.UnitCost != nil && c.Vehicles[vehicleIndex].UnitCost != nil {
				base := *c.Vehicles[vehicleIndex].UnitCost
				if base <= 1000000000-*p.UnitCost {
					cost := base + *p.UnitCost
					c.Vehicles[vehicleIndex].UnitCost = &cost
					c.Vehicles[vehicleIndex].Notes += fmt.Sprintf("\n%s: ¥%d (%s)", name, *p.UnitCost, p.Source)
					continue
				}
			}
		case "26":
			p.UnitCost = legacyPrice(fields, 1)
			vehicleIndex = -1
		default:
			p.UnitCost = legacyGearPrice(fields)
			vehicleIndex = -1
		}
		if match, ok := legacyCatalogueMatch(p); ok {
			p.CatalogID = match.ID
		}
		legacyStack(&p)
		c.Gear = append(c.Gear, p)
	}
	c.Notes = decUnderscore(g["Notes"])
	// These saved prices are purchase totals, not catalog unit prices. Import
	// each lifestyle as one lump sum so prepaid months are not charged twice.
	for _, k := range sortedKeys(g, "LifeStyle") {
		if _, err := strconv.Atoi(strings.TrimPrefix(k, "LifeStyle")); err != nil {
			continue
		}
		fields := strings.Split(g[k], "~")
		if strings.TrimSpace(fields[0]) == "" {
			continue
		}
		p := Possession{Name: decUnderscore(fields[0]), Kind: "lifestyle", Quantity: 1, Raw: g[k], Notes: "Imported as one purchase total; original duration and details retained below."}
		p.UnitCost = legacyPrice(fields, 5)
		c.Lifestyles = append(c.Lifestyles, p)
	}
	for _, k := range sortedKeys(m["Contacts"], "Contact") {
		if _, err := strconv.Atoi(strings.TrimPrefix(k, "Contact")); err != nil {
			continue
		}
		fields := strings.Split(m["Contacts"][k], "~")
		if strings.TrimSpace(fields[0]) == "" {
			continue
		}
		p := Possession{Name: decUnderscore(fields[0]), Kind: "contact", Quantity: 1, Raw: m["Contacts"][k]}
		p.UnitCost = legacyPrice(fields, 8)
		if len(fields) > 5 {
			p.Rating, _ = strconv.Atoi(strings.TrimSpace(fields[5]))
		}
		c.Contacts = append(c.Contacts, p)
	}
	if v, e := strconv.Atoi(m["Karma"]["RemainKarma"]); e == nil {
		c.Karma = v
	}
	if v, e := strconv.Atoi(m["Karma"]["KarmaPool"]); e == nil {
		c.KarmaPool = v
	}
	if c.Name == "" {
		c.Name = decUnderscore(g["Archtype"])
	}
	if c.Name == "" {
		c.Name = "Imported Character"
	}
	c.restoreUnambiguousLimbPairs()
	return c, nil
}

func legacyPriorities(fields map[string]string) (map[string]string, bool) {
	category := map[int]string{1: "Race", 2: "Magic", 3: "Attributes", 4: "Skills", 5: "Resources"}
	result := make(map[string]string, 5)
	for rank := 1; rank <= 5; rank++ {
		code, err := strconv.Atoi(strings.TrimSpace(fields[fmt.Sprintf("Priority%d", rank)]))
		if err != nil || category[code] == "" || result[category[code]] != "" {
			return nil, false
		}
		result[category[code]] = string(rune('A' + rank - 1))
	}
	return result, true
}

func legacyMagicChoice(value string) string {
	v := strings.ToLower(strings.TrimSpace(value))
	switch v {
	case "full magician", "full mage", "hermetic mage", "shaman", "mage":
		return "Full Magician"
	case "aspected magician", "aspected mage", "aspected shaman":
		return "Aspected Magician"
	case "physical adept", "physad adept", "adept":
		return "Adept"
	}
	if strings.HasPrefix(v, "aspected ") {
		return "Aspected Magician"
	}
	if strings.HasSuffix(v, " shaman") {
		return "Full Magician"
	}
	return ""
}

func legacyStack(p *Possession) {
	q := legacyQuantity.FindStringSubmatch(p.Name)
	if len(q) != 2 {
		return
	}
	count, err := strconv.ParseFloat(q[1], 64)
	if err != nil || count <= 0 || count > 1000000 {
		return
	}
	if count == math.Trunc(count) {
		p.Quantity = int(count)
		p.Name = strings.TrimSpace(strings.TrimPrefix(p.Name, q[0]))
		return
	}
	if p.UnitCost == nil {
		return
	}
	price := count * float64(*p.UnitCost)
	if price > 1000000000 || math.Abs(price-math.Round(price)) > 1e-9 {
		return
	}
	unit := *p.UnitCost
	total := int(math.Round(price))
	p.UnitCost = &total
	p.Notes = fmt.Sprintf("Legacy fractional quantity %s at ¥%d each; stored as one ¥%d purchase total.", q[1], unit, total)
}

// These are NSRCG GEAR.DAT category codes, not SR3 catalog IDs. An unknown
// category is deliberately left unpriced instead of guessing a pipe column.
func legacyGearPrice(fields []string) *int {
	if len(fields) == 0 {
		return nil
	}
	index := map[string]int{"1": 6, "2": 6, "3": 7, "4": 7, "5": 5, "6": 6, "8": 6, "9": 5, "10": 4, "11": 3, "13": 4, "14": 4, "20": 5, "21": 5}[strings.TrimSpace(fields[0])]
	if index == 0 {
		return nil
	}
	return legacyPrice(fields, index)
}

var legacyPage = regexp.MustCompile(`(?i)^[a-z][a-z0-9]*[.-][0-9]+`)
var legacyCyberGradeSuffix = regexp.MustCompile(`(?i)\(A\)(?:-used)?$`)

var legacyCatalog struct {
	sync.Once
	byName map[string][]Item
}

func legacyCatalogueMatch(p Possession) (Item, bool) {
	legacyCatalog.Do(func() {
		cat, err := LoadCatalogue()
		if err != nil {
			return
		}
		legacyCatalog.byName = make(map[string][]Item, len(cat.Entries))
		for _, item := range cat.Entries {
			key := item.Kind + ":" + strings.ToLower(strings.Join(strings.Fields(item.Name), " "))
			legacyCatalog.byName[key] = append(legacyCatalog.byName[key], item)
		}
	})
	name := strings.Join(strings.Fields(p.Name), " ")
	if q := legacyQuantity.FindStringSubmatch(name); len(q) == 2 {
		name = strings.TrimSpace(strings.TrimPrefix(name, q[0]))
	}
	if p.Kind == "cyberware" {
		name = legacyCyberGradeSuffix.ReplaceAllString(name, "")
	}
	if p.Kind == "gear" && strings.HasPrefix(name, "ActiveSoft ") {
		// The official catalog has rated Activesoft templates. The skill named
		// after the rating in an NSRCG save is the template's chosen skill.
		if i := strings.Index(name, "] "); i >= 0 {
			name = name[:i+1] + "->"
		}
	}
	key := p.Kind + ":" + strings.ToLower(strings.TrimSpace(name))
	candidates := legacyCatalog.byName[key]
	if len(candidates) == 1 {
		return candidates[0], true
	}
	if p.Kind == "cyberware" && len(candidates) > 1 {
		// A limb-mounted induction pad has zero Essence; a bodyware pad has
		// nonzero Essence. The save records this even when it is alpha grade.
		var matches []Item
		for _, item := range candidates {
			base, err := strconv.ParseFloat(fmt.Sprint(item.Fields["EssCost"]), 64)
			if err == nil && (base > 0) == (p.EssenceCost > 0) {
				matches = append(matches, item)
			}
		}
		if len(matches) == 1 {
			return matches[0], true
		}
	}
	// Duplicate labels with different effects must not be resolved by position.
	return Item{}, false
}

func legacyBookPage(fields []string) string {
	for _, field := range fields {
		if legacyPage.MatchString(strings.TrimSpace(field)) {
			return strings.TrimSpace(field)
		}
	}
	return ""
}

// Missing or malformed prices must stay unresolved, including negative values.
// Explicit zero prices in the save represent free entries and remain zero.
func legacyPrice(fields []string, index int) *int {
	if index >= len(fields) {
		return nil
	}
	value, err := strconv.Atoi(strings.TrimSpace(fields[index]))
	if err != nil || value < 0 || value > 1000000000 {
		return nil
	}
	return &value
}
func decUnderscore(s string) string { return strings.ReplaceAll(s, "_", " ") }
func ParseLeadingInt(s string) int {
	v := attrNum.FindString(strings.TrimSpace(s))
	n, _ := strconv.Atoi(v)
	return n
}

func sortedKeys(items map[string]string, prefix string) []string {
	var keys []string
	for k := range items {
		if strings.HasPrefix(k, prefix) {
			keys = append(keys, k)
		}
	}
	sort.Slice(keys, func(i, j int) bool {
		ni, _ := strconv.Atoi(strings.TrimPrefix(keys[i], prefix))
		nj, _ := strconv.Atoi(strings.TrimPrefix(keys[j], prefix))
		return ni < nj
	})
	return keys
}
