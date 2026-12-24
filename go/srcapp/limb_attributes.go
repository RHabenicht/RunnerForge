package srcapp

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Man & Machine pp. 33–35, 67, 77: natural attributes are retained for
// creation and advancement. Full-limb ratings affect physical derived values.
type LimbAttributeRow struct {
	Position, Name      string
	Strength, Quickness int
	LocalStrength       int // partial replacement only: situational, not full-limb melee average
	Replacement         bool
	Provisional         bool
}
type PhysicalAugmentation struct {
	Limbs                                                        []LimbAttributeRow
	Quickness, MeleeStrength, Body, UnarmedPower, CoordinationTN int
	Issues                                                       []string
	KidStealthPair                                               bool
}

// Only published full/partial replacements with individually identified locations
// participate. Torso and skull do not have Strength or Quickness attributes.
func (p Possession) LimbPositionKind() string {
	switch p.CatalogID {
	case 4325, 4335, 4327, 4337, 4329, 4339:
		return "arm"
	case 4326, 4336, 4345, 4328, 4338, 4331, 4341:
		return "leg"
	}
	return ""
}
func (p Possession) ValidLimbPosition(pos string) bool {
	kind := p.LimbPositionKind()
	return kind != "" && (pos == "left "+kind || pos == "right "+kind)
}
func (ch *Character) limbBaseStrength() (int, bool) {
	if (ch.CustomRace != nil && ch.CustomRace.Name == ch.Race) || ch.Shapeshifter != nil {
		return 0, false
	}
	race := ch.Race
	if v, ok := companionVariants[race]; ok {
		race = v.base
	}
	switch race {
	case "Human", "Elf":
		return 4, true
	case "Dwarf", "Ork":
		return 6, true
	case "Troll":
		return 8, true
	}
	return 0, false
}

// Muscle replacement and the two biological muscle enhancements affect natural
// limbs only. Incompatible or duplicate purchases produce a validation issue
// and no speculative bonus for that affected system.
var muscleReplacementName = regexp.MustCompile(`(?i)^muscle\s+replac(?:ement|\.)(?:\s*\[([1-4])\]|\s+([1-4]))?(?:\s*\([ABCD]\)(?:-used)?)?$`)

func (p Possession) FixedMuscleRating() int {
	switch {
	case p.CatalogID >= 3990 && p.CatalogID <= 3993:
		return p.CatalogID - 3989
	case p.CatalogID >= 4683 && p.CatalogID <= 4686:
		return p.CatalogID - 4682
	case p.CatalogID >= 4687 && p.CatalogID <= 4690:
		return p.CatalogID - 4686
	}
	return 0
}

func muscleReplacementLevel(p Possession) (int, bool) {
	if p.CatalogID >= 3990 && p.CatalogID <= 3993 {
		return p.CatalogID - 3989, true
	}
	if p.CatalogID != 0 {
		return 0, false
	}
	match := muscleReplacementName.FindStringSubmatch(strings.TrimSpace(p.Name))
	if match == nil {
		return 0, false
	}
	for _, value := range match[1:] {
		if value != "" {
			n, _ := strconv.Atoi(value)
			return n, true
		}
	}
	return p.Rating, true
}

func (ch *Character) naturalMuscleBonuses() (s, q int, issues []string) {
	var replacement, augmentation, toner, nr, na, nt int
	for _, p := range ch.Cyberware {
		if level, found := muscleReplacementLevel(p); found {
			if p.Count() < 1 || level < 1 || level > 4 {
				issues = append(issues, "Muscle Replacement requires rating 1–4 and quantity 1")
				continue
			}
			nr += p.Count()
			replacement = level
		}
	}
	for _, p := range ch.Bioware {
		switch {
		case p.CatalogID >= 4683 && p.CatalogID <= 4686:
			if p.Count() < 1 {
				issues = append(issues, "Invalid muscle augmentation quantity")
				continue
			}
			na += p.Count()
			augmentation = p.CatalogID - 4682
		case p.CatalogID >= 4687 && p.CatalogID <= 4690:
			if p.Count() < 1 {
				issues = append(issues, "Invalid muscle toner quantity")
				continue
			}
			nt += p.Count()
			toner = p.CatalogID - 4686
		}
	}
	if nr > 0 && (na > 0 || nt > 0) {
		return 0, 0, append(issues, "Muscle replacement is incompatible with muscle augmentation and muscle toner")
	}
	if nr > 1 {
		issues = append(issues, "Only one muscle replacement rating is supported")
		replacement = 0
	}
	if na > 1 {
		issues = append(issues, "Only one muscle augmentation rating is supported")
		augmentation = 0
	}
	if nt > 1 {
		issues = append(issues, "Only one muscle toner rating is supported")
		toner = 0
	}
	return replacement + augmentation, replacement + toner, issues
}

func (ch *Character) PhysicalAugmentation() PhysicalAugmentation {
	b := ch.EffectiveAttribute("Body") + ch.AdeptPhysicalAttributeBonus("Body")
	q := ch.EffectiveAttribute("Quickness") + ch.AdeptPhysicalAttributeBonus("Quickness")
	s := ch.EffectiveAttribute("Strength") + ch.AdeptPhysicalAttributeBonus("Strength")
	r := PhysicalAugmentation{Body: b, Quickness: q, MeleeStrength: s}
	if ch.Shapeshifter != nil {
		return r
	} // cyberware prohibited; no unsupported form interaction
	bio := ch.BiologicalAugmentation()
	b += bio.Thyroid
	q += bio.Thyroid
	s += bio.Thyroid
	r.Body = b
	ms, mq, issues := ch.naturalMuscleBonuses()
	r.Issues = append(r.Issues, issues...)
	positions := []string{"left arm", "right arm", "left leg", "right leg"}
	slots := map[string][]Possession{}
	for _, p := range ch.Cyberware {
		if p.LimbPositionKind() == "" {
			if p.LimbPosition != "" {
				r.Issues = append(r.Issues, "Limb position on unsupported implant: "+p.Name)
			}
			continue
		}
		pos := strings.ToLower(strings.TrimSpace(p.LimbPosition))
		if !p.ValidLimbPosition(pos) || p.Count() != 1 || p.InstallID == "" {
			r.Issues = append(r.Issues, "Assign a unique host and anatomical limb position: "+p.Name)
			continue
		}
		if _, ok := ch.uniqueHost(p.InstallID); !ok {
			r.Issues = append(r.Issues, "Limb position requires a unique host: "+p.Name)
			continue
		}
		slots[pos] = append(slots[pos], p)
	}
	capacities := map[string]ImplantCapacityRow{}
	for _, row := range ch.ImplantCapacities() {
		capacities[implantKey(row.ID)] = row
	}
	full, partial := 0, 0
	var fullAt [4]bool
	var qAt [4]int
	totalS, totalQ := 0, 0
	baseS, baseOK := ch.limbBaseStrength()
	qLimit := ch.BiologicalNaturalAttribute("Quickness")
	// Body bonuses expressly granted by installed replacements are structural;
	// damage-resistance-only plating and bone lacing are not part of the cap.
	bLimit := b + ch.ProtectiveAugmentation().TorsoBody
	for i := 0; i < 4; i += 2 {
		if len(slots[positions[i]]) == 1 && len(slots[positions[i+1]]) == 1 && slots[positions[i]][0].fullLimb() && slots[positions[i+1]][0].fullLimb() {
			bLimit += 1 + i/2
		}
	}
	for i, pos := range positions {
		row := LimbAttributeRow{Position: pos, Name: "Natural", Strength: s + ms, Quickness: q + mq}
		items := slots[pos]
		if len(items) > 1 {
			row.Provisional = true
			r.Issues = append(r.Issues, "Overlapping limb replacements require review: "+pos)
		}
		if len(items) == 1 {
			p := items[0]
			row.Name = p.Name
			if p.fullLimb() {
				cap, ok := capacities[implantKey(p.InstallID)]
				row.Replacement = true
				row.Strength = baseS
				row.Quickness = 4
				if !baseOK {
					row.Strength = s // explicitly provisional estimate, omit muscle replacement
					row.Provisional = true
					r.Issues = append(r.Issues, "Custom-race cyberlimb base Strength requires GM review: "+p.Name)
				}
				if !ok || cap.Unresolved || cap.Used > cap.Capacity+1e-9 {
					// An invalid accessory does not restore the missing natural limb.
					row.Provisional = true
					r.Issues = append(r.Issues, "Unresolved cyberlimb enhancements; base limb ratings used: "+p.Name)
				} else {
					for _, a := range ch.Cyberware {
						if implantKey(a.InstalledIn) != implantKey(p.InstallID) {
							continue
						}
						switch {
						case a.enhancementKind() == "Strength" && baseOK:
							row.Strength += a.enhancementRating()
						case a.enhancementKind() == "Quickness":
							row.Quickness += a.enhancementRating()
						}
					}
				}
				// M&M p.33 states a Body-based absolute Strength limit.
				// Flag an over-limit base replacement without inventing a lower rating.
				if baseOK && baseS > min(2*bLimit, bLimit+4) {
					row.Provisional = true
					r.Issues = append(r.Issues, "Base cyberlimb Strength exceeds Body-based maximum: "+p.Name)
				} else if baseOK && row.Strength > baseS && row.Strength > min(2*bLimit, bLimit+4) {
					r.Issues = append(r.Issues, "Cyberlimb Strength exceeds Body-based maximum: "+p.Name)
					row.Strength = baseS
					row.Provisional = true
				}
				if row.Quickness > 4 && row.Quickness > min(2*qLimit, qLimit+4) {
					r.Issues = append(r.Issues, "Cyberlimb Quickness exceeds natural maximum: "+p.Name)
					row.Quickness = 4
					row.Provisional = true
				}
				full++
				fullAt[i] = true
				qAt[i] = row.Quickness
			} else {
				row.Provisional = true
				r.Issues = append(r.Issues, "Partial replacement: whole-limb attribute interaction requires review: "+p.Name)
				// M&M p.33: partial enhancements are situational; hand
				// Strength is for gripping, not melee Power.
				if baseOK {
					row.LocalStrength = baseS
					if cap, ok := capacities[implantKey(p.InstallID)]; ok && !cap.Unresolved && cap.Used <= cap.Capacity+1e-9 {
						for _, a := range ch.Cyberware {
							if implantKey(a.InstalledIn) == implantKey(p.InstallID) && a.validPartialStrength(p) {
								row.LocalStrength += a.enhancementRating()
							}
						}
					}
				}
				switch p.CatalogID {
				case 4327, 4337, 4328, 4338:
					partial++
				}
			}
		}
		totalS += row.Strength
		totalQ += row.Quickness
		r.Limbs = append(r.Limbs, row)
	}
	r.MeleeStrength = totalS/4 + 2*bio.Adrenal
	r.Quickness = totalQ / 4
	r.UnarmedPower = min(2, full+partial/2)
	kidStealth := 0
	for _, p := range ch.Cyberware {
		if p.CatalogID == 4345 {
			kidStealth += p.Count()
		}
		if p.CatalogID == 4390 {
			kidStealth += 2 * p.Count()
		}
	}
	r.KidStealthPair = len(slots["left leg"]) == 1 && len(slots["right leg"]) == 1 && slots["left leg"][0].CatalogID == 4345 && slots["right leg"][0].CatalogID == 4345
	if kidStealth > 0 && (!r.KidStealthPair || kidStealth != 2) {
		r.Issues = append(r.Issues, "Kid Stealth cyberlegs must be installed as a matching pair")
	}

	r.Body += ch.ProtectiveAugmentation().TorsoBody
	for i := 0; i < 4; i += 2 {
		if fullAt[i] && fullAt[i+1] {
			if i == 0 {
				r.Body++
			} else {
				r.Body += 2
			}
			d := qAt[i] - qAt[i+1]
			if d < 0 {
				d = -d
			}
			r.CoordinationTN += d
		}
	}
	return r
}
func (ch *Character) AugmentedQuickness() int {
	return ch.PhysicalAugmentation().Quickness + ch.ReflexAugmentation().Quickness + ch.BiologicalAugmentation().Adrenal
}
func (ch *Character) PhysicalAugmentationSummary() string {
	r := ch.PhysicalAugmentation()
	if ch.Shapeshifter != nil {
		return ""
	}
	suffix := ""
	if len(r.Issues) > 0 {
		suffix = " (provisional; review installation findings)"
	}
	detail := ""
	if r.KidStealthPair {
		detail += "; Kid Stealth pair: running multiplier +1, kicking Power +2, jumping Athletics +1 die (situational)"
	}
	for _, l := range r.Limbs {
		if l.LocalStrength > 0 {
			detail += fmt.Sprintf("; %s partial Strength %d (situational)", l.Position, l.LocalStrength)
		}
	}
	return fmt.Sprintf("Augmented Body (limb pairs and torso) %d; average Quickness %d; averaged melee Strength %d; unarmed Power +%d; coordination TN +%d%s", r.Body, r.Quickness, r.MeleeStrength, r.UnarmedPower, r.CoordinationTN, suffix) + detail
}

// Partial Strength uses the same purchased 1–3 point record, with the
// M&M p.33 host-specific price. The stored base is the full-limb price.
func (p Possession) partialStrengthPriceFactor() float64 {
	switch p.CatalogID {
	case 4329, 4331, 4339, 4341:
		return .4 // hands/feet: 20,000 per point
	case 4327, 4328, 4337, 4338:
		return .7 // lower arm/leg: 35,000 per point
	}
	return 1
}
func (p Possession) validPartialStrength(host Possession) bool {
	return p.CatalogID >= 4361 && p.CatalogID <= 4365 && p.CatalogID%2 == 1 && host.partialStrengthPriceFactor() != 1
}

// Muscle replacement improves Quickness but does not increase Reaction
// (SR3 p.301). Recompute the four-limb average without that contribution.
func (ch *Character) ReactionQuickness() int {
	r := ch.PhysicalAugmentation()
	if ch.Shapeshifter != nil {
		return r.Quickness
	}
	replacement, count := 0, 0
	for _, p := range ch.Cyberware {
		if level, known := muscleReplacementLevel(p); known && level >= 1 && level <= 4 && p.Count() > 0 {
			replacement = level
			count += p.Count()
		}
	}
	for _, p := range ch.Bioware {
		if p.CatalogID >= 4683 && p.CatalogID <= 4690 && p.Count() > 0 {
			count = 0
			break
		}
	}
	q := r.Quickness
	if count == 1 && len(r.Limbs) == 4 {
		sum := 0
		for _, l := range r.Limbs {
			sum += l.Quickness
			if !l.Replacement {
				sum -= replacement
			}
		}
		q = sum / 4
	}
	return q + ch.ReflexAugmentation().Quickness
}
