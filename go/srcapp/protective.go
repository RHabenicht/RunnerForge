package srcapp

import "fmt"

// SR3 pp.300,303; M&M pp.27–35,68. These are damage-resistance
// bonuses, not natural Body for healing, advancement or limb strength limits.
type ProtectiveAugmentation struct {
	Body, Ballistic, Impact, TorsoBody, ReplacementUnits int
	Issues                                               []string
}

func (ch *Character) ProtectiveAugmentation() ProtectiveAugmentation {
	var r ProtectiveAugmentation
	if ch.Shapeshifter != nil {
		return r
	}
	slots := map[string][]Possession{}
	for _, p := range ch.Cyberware {
		pos := p.LimbPosition
		if p.torso() {
			pos = "torso"
		} else if p.skull() {
			pos = "head"
		} else if !p.ValidLimbPosition(pos) {
			continue
		}
		slots[pos] = append(slots[pos], p)
	}
	// Half replacement units: full limb or torso = 2; partial or skull = 1.
	for pos, ps := range slots {
		if len(ps) != 1 || ps[0].Count() != 1 {
			r.Issues = append(r.Issues, "Protective replacement count requires review: "+pos)
			continue
		}
		p := ps[0]
		if _, ok := ch.uniqueHost(p.InstallID); !ok {
			r.Issues = append(r.Issues, "Protective replacement requires unique host: "+pos)
			continue
		}
		if p.fullLimb() || p.torso() {
			r.ReplacementUnits += 2
		} else {
			r.ReplacementUnits++
		}
		if p.torso() {
			r.TorsoBody = 1
		}
	}
	// Only complete replacement equivalents reduce protection (p.33).
	replacements := r.ReplacementUnits / 2
	reduce := max(0, replacements-2)
	apply := func(b, ba, i int) {
		if replacements > 4 {
			return
		}
		r.Body += max(0, b-reduce)
		r.Ballistic += max(0, ba-reduce)
		r.Impact += max(0, i-reduce)
	}
	var bone, skin []Possession
	for _, p := range ch.Cyberware {
		switch {
		case p.CatalogID >= 3920 && p.CatalogID <= 3924:
			bone = append(bone, p)
		case p.CatalogID >= 3934 && p.CatalogID <= 3939:
			skin = append(skin, p)
		}
	}
	for _, p := range ch.Bioware {
		if p.CatalogID >= 4693 && p.CatalogID <= 4695 {
			skin = append(skin, p)
		}
	}
	if len(bone) > 1 || (len(bone) == 1 && bone[0].Count() != 1) {
		r.Issues = append(r.Issues, "Only one type of bone lacing may be installed")
	} else if len(bone) == 1 {
		switch bone[0].CatalogID {
		case 3920:
			apply(1, 0, 1)
		case 3921:
			apply(1, 0, 2)
		case 3922:
			apply(1, 1, 0)
		case 3923:
			apply(1, 0, 0)
		case 3924:
			apply(2, 1, 1)
		}
	}
	if len(skin) > 1 || (len(skin) == 1 && skin[0].Count() != 1) {
		r.Issues = append(r.Issues, "Dermal plating, dermal sheathing and orthoskin are mutually exclusive; select one rating")
	} else if len(skin) == 1 {
		id := skin[0].CatalogID
		switch {
		case id >= 3934 && id <= 3936:
			apply(id-3933, 0, 0)
		case id >= 3937 && id <= 3939:
			n := id - 3936
			apply(n+1, 0, (n+1)/2)
		case id == 4693:
			apply(0, 0, 1)
		case id == 4694:
			apply(0, 1, 1)
		case id == 4695:
			apply(0, 1, 2)
		}
	}
	return r
}
func (ch *Character) ProtectiveAugmentationSummary() string {
	p := ch.ProtectiveAugmentation()
	if ch.Shapeshifter != nil {
		return ""
	}
	if p.Body+p.Ballistic+p.Impact+p.TorsoBody == 0 && len(p.Issues) == 0 {
		return ""
	}
	armor := ch.LimbArmor()
	return fmt.Sprintf("Protective implants: damage-resistance Body +%d (torso +%d separately); natural-tissue ballistic +%d / impact +%d; implant armor total %d/%d (excludes worn armor)", p.Body, p.TorsoBody, p.Ballistic, p.Impact, p.Ballistic+armor.Ballistic, p.Impact+armor.Impact)
}
