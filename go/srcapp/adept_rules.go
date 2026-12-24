package srcapp

import (
	"fmt"
	"strings"
)

// SR3 pp.168–170, MITS pp.149–151, SOTA:2064 pp.64–68.
// Levelled powers use their purchased level, not the one-level catalog cost.
var adeptLevelCost = map[int]float64{
	4791: .5, 4792: .25, 4794: .25, 4795: .25, 4796: .25, 4799: .25,
	4804: .5, 4805: .5, 4813: .25, 4818: .5, 4823: .25, 4825: .25,
	4826: .25, 4827: .5, 4828: .5, 4829: .25, 4830: .5, 4831: .5,
	4855: .25, 4856: .25, 4857: .5, 4868: 1, 4869: 1, 4878: .5,
	4882: .5, 4889: .5, 4890: .25, 4892: .25, 4893: .5, 4894: .25,
	4895: .25, 4897: .25, 4901: .25, 4905: .25,
}

// Correct entries independently checked against SOTA:2064. Keep the original
// IDs so characters saved in earlier versions still resolve to the same power.
var adeptCostCorrections = map[int]float64{4812: 1, 4855: .25, 4872: .25}

func (ch *Character) AdeptPowerCost(index, rating int) (float64, bool) {
	if cost, known := ch.AdeptPhysicalAttributeCost(index, rating); known {
		return cost, true
	}
	if index < 0 || index >= len(ch.AdeptPowers) {
		return 0, false
	}
	p := ch.AdeptPowers[index]
	p.Rating = rating
	if unit, ok := adeptLevelCost[p.CatalogID]; ok {
		return unit * float64(max(0, rating)), true
	}
	if level, known := improvedReflexesLevel(p); known && level >= 1 && level <= 3 {
		return []float64{0, 2, 3, 5}[level], true
	}
	// Specific fixed-level or one-purchase powers: catalog cost is already the
	// complete cost. Never multiply it by an arbitrary edited rating.
	if it, ok := eligibilityItem(p.CatalogID); ok && it.Kind == "adept_powers" {
		if cost, ok := adeptCostCorrections[p.CatalogID]; ok {
			return cost, true
		}
		var cost float64
		if _, err := fmt.Sscan(fmt.Sprint(it.Fields["AdeptCost"]), &cost); err == nil && cost >= 0 {
			return cost, true
		}
	}
	return 0, false
}

func (ch *Character) adeptLevel(id int) int {
	if ch.MagicChoice() != "Adept" || ch.Magic() <= 0 || !ch.AdeptPowersActive() {
		return 0
	}
	total := 0
	for _, p := range ch.AdeptPowers {
		if p.CatalogID == id && p.Count() == 1 && p.Rating > 0 {
			total += p.Rating
		}
	}
	return total
}

func (ch *Character) CombatSenseLevel() int {
	if ch.MagicChoice() != "Adept" || ch.Magic() <= 0 || !ch.AdeptPowersActive() {
		return 0
	}
	level := 0
	for _, p := range ch.AdeptPowers {
		if p.CatalogID >= 4800 && p.CatalogID <= 4802 && p.Count() == 1 {
			level = max(level, p.CatalogID-4799)
		}
	}
	return level
}

func (ch *Character) MysticArmor() int { return ch.adeptLevel(4878) }

func (ch *Character) AdeptEffectsSummary() string {
	var effects []string
	if level := ch.CombatSenseLevel(); level > 0 {
		effects = append(effects, fmt.Sprintf("Combat Sense +%d Combat Pool; %s usable on surprise Reaction Tests", level, []string{"", "one quarter", "one half", "all"}[level]))
	}
	for _, entry := range []struct {
		id    int
		label string
	}{
		{4878, "Mystic Armor: +%d Impact (also astral)"},
		{4799, "Body Control: +%d toxin/disease resistance dice"},
		{4818, "Enhanced Perception: +%d perception dice"},
		{4869, "Magic Resistance: +%d spell resistance dice"},
		{4882, "Pain Resistance: ignore modifiers from %d damage boxes"},
		{4889, "Rapid Healing: +%d healing/Deadly wound effect dice"},
	} {
		if level := ch.adeptLevel(entry.id); level > 0 {
			effects = append(effects, fmt.Sprintf(entry.label, level))
		}
	}
	for _, skill := range ch.Skills {
		if n := ch.ImprovedAbilityDice(skill); n > 0 {
			effects = append(effects, fmt.Sprintf("Improved Ability (%s): +%d test dice, +%d when defaulting", skill.Name, n, n/2))
		}
	}
	if len(effects) == 0 {
		return ""
	}
	return "Adept effects: " + strings.Join(effects, "; ") + "."
}

func (ch *Character) AdeptLevelIssues() []string {
	var issues []string
	physical := map[string]int{}
	ordinary, above := map[string]int{}, map[string]int{}
	levels := map[int]int{}
	abilityLevels := map[string]int{}
	combatSense := 0
	for _, p := range ch.AdeptPowers {
		if p.Count() != 1 {
			issues = append(issues, "Use individual adept power records with quantity 1: "+p.Name)
		}
		if name, high := improvedPhysicalAttribute(p); name != "" {
			if p.Rating < 1 {
				issues = append(issues, "Improved Physical Attribute requires a positive level: "+p.Name)
			}
			physical[name] += max(0, p.Rating)
			if p.Count() == 1 {
				if high {
					above[name] += max(0, p.Rating)
				} else {
					ordinary[name] += max(0, p.Rating)
				}
			}
		} else if _, ok := adeptLevelCost[p.CatalogID]; ok {
			if p.Rating < 1 {
				issues = append(issues, "Adept power requires a positive level: "+p.Name)
			}
			if p.CatalogID >= 4826 && p.CatalogID <= 4831 {
				target := ch.improvedAbilityTarget(p)
				if target == "" {
					issues = append(issues, "Choose the base skill for Improved Ability in Notes: "+p.Name)
				} else {
					abilityLevels[target] += max(0, p.Rating)
				}
			} else {
				levels[p.CatalogID] += max(0, p.Rating)
			}
		}
		if p.CatalogID >= 4800 && p.CatalogID <= 4802 {
			combatSense++
			if p.CatalogID-4799 > ch.Magic() {
				issues = append(issues, "Combat Sense level exceeds Magic")
			}
		}
		if level, ok := improvedReflexesLevel(p); ok && level > ch.Magic() {
			issues = append(issues, "Improved Reflexes level exceeds Magic")
		}
	}
	if combatSense > 1 {
		issues = append(issues, "Combat Sense levels do not stack; choose one")
	}
	for _, name := range []string{"Body", "Quickness", "Strength"} {
		// Later career attribute advances do not retroactively reprice
		// purchased powers. Creation must use the correct purchase tier.
		if !ch.Career {
			natural, limit := ch.adeptPhysicalAttributeBounds(name)
			room := max(0, limit-natural)
			if ordinary[name] > room {
				issues = append(issues, fmt.Sprintf("Improved Physical Attribute (%s): %d level(s) exceed racial modified limit %d; use the above-limit power (1 PP per level).", name, ordinary[name]-room, limit))
			}
			if above[name] > 0 && ordinary[name] < room {
				issues = append(issues, fmt.Sprintf("Above-limit Improved Physical Attribute (%s): reach racial modified limit %d with ordinary levels first.", name, limit))
			}
		}
		if physical[name] > ch.Magic() {
			issues = append(issues, "Improved Physical Attribute levels exceed Magic: "+name)
		}
	}
	for _, p := range ch.AdeptPowers {
		if level, ok := levels[p.CatalogID]; ok && level > ch.Magic() {
			issues = append(issues, "Adept power levels exceed Magic: "+p.Name)
			delete(levels, p.CatalogID)
		}
	}
	for _, skill := range ch.Skills {
		target := strings.ToLower(skill.Name)
		if level := abilityLevels[target]; level > min(skill.Rating, ch.Magic()) {
			issues = append(issues, "Improved Ability dice exceed base skill or Magic: "+skill.Name)
		}
	}
	if ch.adeptLevel(4882) > 0 {
		for _, p := range ch.Bioware {
			if p.Count() > 0 && (p.CatalogID == 4740 || (p.CatalogID >= 4728 && p.CatalogID <= 4736)) {
				issues = append(issues, "Pain Resistance is incompatible with pain editors or damage compensators (Man & Machine p.79)")
				break
			}
		}
	}
	if level := ch.adeptLevel(4818); level > ch.BiologicalNaturalAttribute("Intelligence") {
		issues = append(issues, "Enhanced Perception levels exceed Intelligence")
	}
	return issues
}

// Improved Ability supplies test dice, not an increase to the base skill.
// Notes names the chosen skill for newly purchased category templates; legacy
// saves carry the skill name after a slash.
func (ch *Character) improvedAbilityTarget(p Possession) string {
	target := strings.TrimSpace(p.Notes)
	if i := strings.Index(p.Name, "/"); i >= 0 {
		target = strings.TrimSpace(p.Name[i+1:])
	}
	target = legacySkillAttribute.ReplaceAllString(target, "")
	for _, skill := range ch.Skills {
		if strings.EqualFold(skill.Name, target) || strings.EqualFold(strings.TrimPrefix(skill.Name, "P:"), target) {
			return strings.ToLower(skill.Name)
		}
	}
	return ""
}

func (ch *Character) ImprovedAbilityDice(skill Rated) int {
	if ch.MagicChoice() != "Adept" || ch.Magic() <= 0 || !ch.AdeptPowersActive() {
		return 0
	}
	total := 0
	for _, p := range ch.AdeptPowers {
		if p.CatalogID >= 4826 && p.CatalogID <= 4831 && p.Count() == 1 && ch.improvedAbilityTarget(p) == strings.ToLower(skill.Name) {
			total += max(0, p.Rating)
		}
	}
	return min(total, min(skill.Rating, ch.Magic()))
}

func (p Possession) FixedAdeptRating() int {
	switch id := p.CatalogID; {
	case id >= 4800 && id <= 4802:
		return id - 4799
	case id >= 4807 && id <= 4808:
		return id - 4806
	case id >= 4815 && id <= 4816:
		return id - 4814
	case id >= 4821 && id <= 4822:
		return id - 4820
	case id >= 4838 && id <= 4840:
		return id - 4837
	case id == 4858:
		return 1
	case id >= 4863 && id <= 4865:
		return id - 4862
	case id >= 4883 && id <= 4885:
		return id - 4882
	}
	return 0
}
