package srcapp

import (
	"fmt"
	"math"
)

var PossessionGroups = []string{"Gear", "Cyberware", "Bioware", "Spells", "Adept powers", "Vehicles", "Cyberdecks", "Edges / Flaws", "Contacts", "Totems", "Magic gear", "Lifestyles"}

func (ch *Character) Possessions(group string) *[]Possession {
	switch group {
	case "Gear":
		return &ch.Gear
	case "Cyberware":
		return &ch.Cyberware
	case "Bioware":
		return &ch.Bioware
	case "Spells":
		return &ch.Spells
	case "Adept powers":
		return &ch.AdeptPowers
	case "Vehicles":
		return &ch.Vehicles
	case "Cyberdecks":
		return &ch.Decks
	case "Edges / Flaws":
		return &ch.EdgesFlaws
	case "Contacts":
		return &ch.Contacts
	case "Lifestyles":
		return &ch.Lifestyles
	case "Totems":
		return &ch.Totems
	case "Magic gear":
		return &ch.MagicGear
	}
	return nil
}
func (p Possession) Count() int {
	if p.Quantity == 0 {
		return 1
	}
	return p.Quantity
}
func (ch *Character) ReplacePossession(group string, index int, p *Possession) error {
	list := ch.Possessions(group)
	if list == nil || index < 0 || index >= len(*list) {
		return fmt.Errorf("no selected item")
	}
	before := 0.0
	if group == "Cyberware" && ch.LegacyEssence != nil {
		for _, cy := range ch.Cyberware {
			before += ch.CyberwareEssence(cy)
		}
	}
	if p == nil {
		*list = append((*list)[:index], (*list)[index+1:]...)
	} else {
		replacement := *p
		if group == "Adept powers" {
			replacement.NormalizePhysicalAdeptPower()
		}
		(*list)[index] = replacement
	}
	if group == "Cyberware" && ch.LegacyEssence != nil {
		change := before
		for _, cy := range ch.Cyberware {
			change -= ch.CyberwareEssence(cy)
		}
		if math.Abs(change) < 1e-9 {
			change = 0
		}
		value := *ch.LegacyEssence + change
		ch.LegacyEssence = &value
		if change != 0 && ch.LegacyMagic != nil {
			ch.LegacyWarnings = append(ch.LegacyWarnings, "Cyberware changed: imported Magic requires review.")
		}
	}
	return nil
}

type ResourceAllocation struct {
	Spent  int
	Issues []string
}

func (ch *Character) ResourceAllocation() ResourceAllocation {
	var result ResourceAllocation
	if ch.SpellPointsPurchased > 0 && ch.SpellPointsPurchased <= 50 {
		result.Spent += 25000 * ch.SpellPointsPurchased
	}
	for _, group := range []string{"Gear", "Cyberware", "Bioware", "Vehicles", "Cyberdecks", "Magic gear", "Contacts", "Lifestyles"} {
		for _, p := range *ch.Possessions(group) {
			if p.UnitCost == nil {
				result.Issues = append(result.Issues, "Price not set: "+p.Name)
				continue
			}
			if *p.UnitCost < 0 || *p.UnitCost > 1000000000 || p.Count() < 1 || p.Count() > 1000000 {
				result.Issues = append(result.Issues, "Invalid price or quantity: "+p.Name)
				continue
			}
			if group == "Cyberware" {
				result.Spent += ch.CyberwareUnitCost(p) * p.Count()
			} else if group == "Bioware" {
				result.Spent += ch.BiowareUnitCost(p) * p.Count()
			} else {
				result.Spent += p.ChargedUnitCost() * p.Count()
			}
		}
	}
	if !ch.Career && result.Spent > ch.ResourceBudget() {
		result.Issues = append(result.Issues, fmt.Sprintf("Resource budget exceeded (¥%d / ¥%d).", result.Spent, ch.ResourceBudget()))
	}
	return result
}
