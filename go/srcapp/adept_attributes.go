package srcapp

import (
	"fmt"
	"strings"
)

// SR3 pp. 41, 169: Improved Physical Attribute is a natural increase. The
// catalog has separate ordinary and above-limit entries for each attribute.
func improvedPhysicalAttribute(p Possession) (name string, aboveLimit bool) {
	switch p.CatalogID {
	case 4832:
		return "Body", false
	case 4833:
		return "Body", true
	case 4834:
		return "Strength", false
	case 4835:
		return "Strength", true
	case 4836:
		return "Quickness", false
	case 4837:
		return "Quickness", true
	}
	// Older saved powers can lack catalog IDs. Only accept the six published
	// catalog names, not arbitrary custom powers that happen to contain 'Attr'.
	if p.CatalogID != 0 {
		return "", false
	}
	// The optional legacy level suffix is separate from the power identity.
	nameOnly := strings.TrimSpace(p.Name)
	nameOnly = strings.TrimSuffix(nameOnly, "*")
	nameOnly = legacyPowerLevel.ReplaceAllString(nameOnly, "")
	nameOnly = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(nameOnly), "*"))
	key := strings.ToLower(nameOnly)
	aboveLimit = strings.HasSuffix(key, ">racmod")
	key = strings.TrimSpace(strings.TrimSuffix(key, ">racmod"))
	switch key {
	case "imp. phys. attr.(bod)", "imp. physical attr.(bod)", "improved physical attribute (body)":
		return "Body", aboveLimit
	case "imp. physical attr.(str)", "imp. phys. attr.(str)", "improved physical attribute (strength)":
		return "Strength", aboveLimit
	case "imp. physical attr.(qck)", "imp. phys. attr.(qck)", "improved physical attribute (quickness)":
		return "Quickness", aboveLimit
	}
	return "", false
}

// Each catalog row has one fixed per-level rate. The creation validator
// enforces the racial limit separately; editing one row must not silently
// change its price to that of another row.
func (p Possession) PhysicalAdeptCost(rating int) (float64, bool) {
	name, above := improvedPhysicalAttribute(p)
	if name == "" {
		return 0, false
	}
	unit := .5
	if above {
		unit = 1
	}
	return unit * float64(max(0, rating)), true
}

// Active modifiers are derived from the selected attribute and total level,
// not from a potentially corrupt imported modifier string.
func (p Possession) PhysicalAdeptModifier(rating int) (string, bool) {
	name, _ := improvedPhysicalAttribute(p)
	if name == "" {
		return "", false
	}
	abbr := map[string]string{"Body": "BOD", "Quickness": "QCK", "Strength": "STR"}[name]
	return fmt.Sprintf("+%d%s", max(0, rating), abbr), true
}

// NormalizePhysicalAdeptPower repairs active data, leaving the original
// legacy record (Raw) intact for provenance and lossless import.
func (p *Possession) NormalizePhysicalAdeptPower() bool {
	name, above := improvedPhysicalAttribute(*p)
	if name == "" {
		return false
	}
	p.CatalogID = map[string]int{"Body": 4832, "Strength": 4834, "Quickness": 4836}[name]
	if above {
		p.CatalogID++
	}
	p.Modifiers, _ = p.PhysicalAdeptModifier(p.Rating)
	cost, _ := p.PhysicalAdeptCost(p.Rating)
	p.PointCost = &cost
	return true
}

func (ch *Character) AdeptPhysicalAttributeCost(index, rating int) (float64, bool) {
	if index < 0 || index >= len(ch.AdeptPowers) {
		return 0, false
	}
	return ch.AdeptPowers[index].PhysicalAdeptCost(rating)
}

// Determine the natural, non-adept rating and applicable racial limit.
// Shapeshifters purchase these powers for their human form.
func (ch *Character) adeptPhysicalAttributeBounds(name string) (natural, limit int) {
	natural, limit = ch.biologicalNaturalAttributeWithoutAdept(name), ch.RacialModifiedLimit(name)
	if ch.Shapeshifter != nil {
		natural, limit = ch.FormAttribute(name, "Human"), ch.formLimit(name, "Human")
	}
	return
}

func (ch *Character) AdeptPhysicalAttributeBonus(name string) int {
	if !ch.AdeptPowersActive() {
		return 0
	}
	return ch.adeptPhysicalAttributeLevels(name)
}

func (ch *Character) adeptPhysicalAttributeLevels(name string) int {
	if !physicalAttribute(name) || ch.MagicChoice() != "Adept" || ch.Magic() < 1 {
		return 0
	}
	bonus := 0
	for _, p := range ch.AdeptPowers {
		if attr, _ := improvedPhysicalAttribute(p); attr == name && p.Rating > 0 && p.Count() == 1 {
			bonus += p.Rating
		}
	}
	return bonus
}
