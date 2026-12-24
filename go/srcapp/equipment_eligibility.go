package srcapp

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

// SR3 pp. 60, 270. Read only unambiguous numeric Availability values;
// modifiers such as +2/+12hrs and parent-dependent values are not standalone TNs.
var absoluteAvailability = regexp.MustCompile(`^([0-9]+)(?:\s*/\s*[0-9][^/]*)?$`)

func availabilityTarget(raw string) (int, bool) {
	s := strings.TrimSpace(raw)
	if strings.EqualFold(s, "always") {
		return 0, true
	}
	m := absoluteAvailability.FindStringSubmatch(s)
	if m == nil {
		return 0, false
	}
	v, err := strconv.Atoi(m[1])
	return v, err == nil
}

var eligibilityCatalogue struct {
	sync.Once
	entries map[int]Item
}

func eligibilityItem(id int) (Item, bool) {
	eligibilityCatalogue.Do(func() {
		c, err := LoadCatalogue()
		if err != nil {
			return
		}
		eligibilityCatalogue.entries = make(map[int]Item, len(c.Entries))
		for _, i := range c.Entries {
			eligibilityCatalogue.entries[i.ID] = i
		}
	})
	i, ok := eligibilityCatalogue.entries[id]
	return i, ok
}

// Numeric ratings are taken from the catalog, not editable display text.
// The explicit cyberware ranges below are device ratings, not MP, quantities,
// or vehicle statistics. Custom entries are checked only if an explicit rating
// has been entered. A catalog with no published rating is not presumed rated.
func catalogueDeviceRating(i Item) (int, bool) {
	if v, err := strconv.Atoi(strings.TrimSpace(fmt.Sprint(i.Fields["Rating"]))); err == nil && v > 0 {
		return v, true
	}
	if r, ok := coreUtilityCatalogueRating(i); ok {
		return r, true
	}
	id := i.ID
	switch {
	case i.Kind == "cyberware" && id >= 4019 && id <= 4036:
		return (id-4019)/2 + 1, true
	case i.Kind == "cyberware" && id >= 4037 && id <= 4045:
		return id - 4036, true
	case i.Kind == "cyberware" && id >= 4515 && id <= 4524:
		return id - 4514, true
	case i.Kind == "bioware" && id >= 4696 && id <= 4705:
		return id - 4695, true
	case i.Kind == "bioware" && id >= 4728 && id <= 4736:
		return id - 4727, true
	}
	return 0, false
}
func (ch *Character) CreationEquipmentIssues() []string {
	if ch.Career {
		return nil
	}
	var issues []string
	for _, g := range []string{"Gear", "Cyberware", "Bioware", "Vehicles", "Cyberdecks", "Magic gear"} {
		for _, p := range *ch.Possessions(g) {
			if p.Count() < 1 {
				continue
			}
			i, ok := eligibilityItem(p.CatalogID)
			if !ok {
				if p.Rating > 6 {
					issues = append(issues, fmt.Sprintf("Creation device rating %d exceeds 6 (verify custom/legacy entry): %s", p.Rating, p.Name))
				}
				continue
			}
			// No fabricated availability for catalog entries with inherited or missing values.
			if a, known := availabilityTarget(fmt.Sprint(i.Fields["Availability"])); known {
				if g == "Cyberware" {
					switch implantGrade(p.Grade) {
					case "beta":
						a += 5
					case "delta":
						a += 9
					}
				}
				if g == "Bioware" && p.IsCulturedBioware() && !p.IntrinsicCultured() {
					a += 2
				}
				if a > 8 {
					issues = append(issues, fmt.Sprintf("Creation Availability %d exceeds 8: %s", a, p.Name))
				}
			}
			if r, known := catalogueDeviceRating(i); known {
				// Editing a fixed-rating record downward must not evade a restriction.
				r = max(r, p.Rating)
				if r > 6 {
					issues = append(issues, fmt.Sprintf("Creation device rating %d exceeds 6: %s", r, p.Name))
				}
			}
		}
	}
	return issues
}

func (p Possession) torsoAssistedEntry() bool { return p.CatalogID >= 4373 && p.CatalogID <= 4378 }
func (p Possession) enhancementRating() int {
	id := p.CatalogID
	switch {
	case id >= 4349 && id <= 4359 && id%2 == 1:
		return (id-4349)/2 + 1
	case id >= 4361 && id <= 4371 && id%2 == 1:
		return (id-4361)/2 + 1
	case id >= 4373 && id <= 4375:
		return id - 4369
	case id >= 4376 && id <= 4378:
		return id - 4372
	}
	return 0
}
func (ch *Character) hasUniqueCybertorso() bool {
	count := 0
	for _, p := range ch.Cyberware {
		if p.torso() {
			if p.Count() != 1 || p.InstalledIn != "" {
				return false
			}
			count++
			if _, _, ok := p.CyberGrade(); !ok {
				return false
			}
		}
	}
	return count == 1
}

// M&M pp. 36–40. A full/lower cyberleg includes its replacement foot;
// only a standalone foot or a replacement that includes a foot is eligible.
func (p Possession) syntheticLimb() bool {
	switch p.CatalogID {
	case 4323, 4324, 4325, 4326, 4327, 4328, 4329, 4331:
		return true
	}
	return false
}
func (p Possession) replacementModification() bool {
	switch p.CatalogID {
	case 4330, 4332, 4340, 4342:
		return true
	}
	return false
}
func (p Possession) anatomicalHostIssue(h Possession) string {
	valid := true
	requirement := ""
	switch p.CatalogID {
	case 4330, 4332, 4340, 4342:
		valid = map[int]int{4330: 4329, 4332: 4331, 4340: 4339, 4342: 4341}[p.CatalogID] == h.CatalogID
		requirement = "the corresponding cyberhand or cyberfoot"
	case 100542:
		valid = h.LimbPositionKind() == "arm"
		requirement = "a cyberhand or arm replacement including a hand"
	case 4447, 4448, 4449, 4450, 4451, 4452:
		valid = h.LimbPositionKind() != "" || h.torso()
		requirement = "a cyberlimb or cybertorso"
	case 4348:
		valid = h.LimbPositionKind() != ""
		requirement = "a cyberlimb"
	case 4416:
		valid = h.LimbPositionKind() != ""
		requirement = "a cyberlimb (not a skull or torso)"
	case 4417:
		valid = h.fullLimb() && h.LimbPositionKind() == "arm"
		requirement = "a full cyberarm (articulated arm mounting requires review)"
	case 4428, 4429:
		valid = h.LimbPositionKind() == "leg"
		requirement = "a cyberfoot or leg replacement including a foot"
	case 4439, 4440:
		valid = h.skull()
		requirement = "a cyberskull"
	case 4534:
		valid = h.fullLimb() || h.CatalogID == 4327 || h.CatalogID == 4328 || h.CatalogID == 4337 || h.CatalogID == 4338
		requirement = "a full limb or lower arm/leg replacement"
	}
	if !valid {
		return "Implant requires " + requirement + ": " + p.Name
	}
	return ""
}
func (ch *Character) EquipmentDependencyIssues() []string {
	var issues []string
	count := func(lo, hi int) int {
		n := 0
		for _, p := range ch.Cyberware {
			if p.CatalogID >= lo && p.CatalogID <= hi && p.Count() > 0 {
				n += p.Count()
			}
		}
		return n
	}
	add := func(b bool, s string) {
		if b {
			issues = append(issues, s)
		}
	}
	add(count(3984, 3984) > 0 && count(3983, 3983) == 0, "Tracheal vent requires an internal air tank")
	add(count(4545, 4545) > 0 && count(3920, 3924) > 0, "Flex hands are incompatible with bone lacing")
	add(count(4275, 4277) > 0 && count(4239, 4242)+count(4297, 4299) == 0, "Chipjack expert driver requires a chipjack")
	// A smartlink accessory can use a complete system or separately purchased
	// processor. Full subsystem wiring and external substitutions remain review items.
	smart := count(4064, 4065) + count(4068, 4069) + count(4319, 4320) + count(4525, 4526)
	add(count(4066, 4067)+count(4073, 4074) > 0 && smart == 0, "Smartlink range finder or safety requires a smartlink system")
	add(count(4302, 4303) > 0 && count(4301, 4301) == 0, "Router ports require a router")
	if count(4301, 4301) > 0 {
		add(count(4302, 4303) > 10*count(4301, 4301), "Router ports exceed ten per installed router")
	}
	for _, p := range ch.Cyberware {
		if p.Count() < 1 {
			continue
		}
		id := p.CatalogID
		mustHost := id == 4416 || id == 4417 || id == 4428 || id == 4429 || id == 4439 || id == 4440 || id == 4534 || (id >= 4515 && id <= 4524)
		if mustHost && implantKey(p.InstalledIn) == "" {
			issues = append(issues, "Implant needs a host assignment: "+p.Name)
		}
	}
	// M&M p.62: one implant of a specific type; repeatable reflex recorders
	// and chemical glands are intentionally excluded from this verified subset.
	families := [][2]int{{4671, 4672}, {4673, 4673}, {4677, 4677}, {4678, 4678}, {4679, 4681}, {4682, 4682}, {4691, 4691}, {4692, 4692}, {4693, 4695}, {4696, 4705}, {4706, 4706}, {4707, 4707}, {4708, 4710}, {4711, 4712}, {4716, 4719}, {4720, 4723}, {4726, 4727}, {4728, 4736}, {4737, 4739}, {4740, 4740}, {4743, 4743}, {4744, 4745}, {4748, 4748}, {4749, 4749}}
	for _, f := range families {
		n := 0
		name := ""
		for _, p := range ch.Bioware {
			if p.CatalogID >= f[0] && p.CatalogID <= f[1] && p.Count() > 0 {
				n += p.Count()
				if name == "" {
					name = p.Name
				}
			}
		}
		if n > 1 {
			issues = append(issues, "Only one bioware implant of this type is permitted: "+name)
		}
	}
	n := 0
	for _, p := range ch.Bioware {
		if (p.CatalogID >= 4714 && p.CatalogID <= 4715 || p.CatalogID >= 4746 && p.CatalogID <= 4747) && p.Count() > 0 {
			n += p.Count()
		}
	}
	add(n > 1, "Only one tailored pheromone implant is permitted, basic or cultured")
	return issues
}

// Unresolved data are advisory, not treated as Availability zero or grounds
// for forbidding legitimate custom gear. Preserve these review items on sheets.
func (ch *Character) EquipmentAvailabilityReview() []string {
	if ch.Career {
		return nil
	}
	var issues []string
	counts := map[string]int{}
	legacyUnmatched := map[string]int{}
	for _, g := range []string{"Gear", "Cyberware", "Bioware", "Vehicles", "Cyberdecks", "Magic gear"} {
		for _, p := range *ch.Possessions(g) {
			i, ok := eligibilityItem(p.CatalogID)
			if !ok {
				if ch.LegacyText != "" && strings.Contains(p.Raw, "~") {
					legacyUnmatched[g]++
				} else {
					message := "Availability not verified for custom/legacy item: " + p.Name
					if counts[message] == 0 {
						issues = append(issues, message)
					}
					counts[message]++
				}
				continue
			}
			raw := fmt.Sprint(i.Fields["Availability"])
			if _, known := availabilityTarget(raw); !known {
				message := "Availability requires source/host review: " + p.Name
				if counts[message] == 0 {
					issues = append(issues, message)
				}
				counts[message]++
			}
		}
	}
	var review []string
	for _, issue := range issues {
		if counts[issue] > 1 {
			issue += fmt.Sprintf(" (%d entries)", counts[issue])
		}
		review = append(review, issue)
	}
	for _, group := range []string{"Gear", "Cyberware", "Bioware", "Vehicles", "Cyberdecks", "Magic gear"} {
		if n := legacyUnmatched[group]; n > 0 {
			review = append(review, fmt.Sprintf("%d imported %s entries lack an unambiguous catalog match; their saved prices and source references are retained, but availability needs review in the inventory.", n, group))
		}
	}
	return review
}
