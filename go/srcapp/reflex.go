package srcapp

import "fmt"

// SR3 pp.300–303; M&M pp.30,66,74,77. Physical mode only, installed
// active reflex systems. Unknown legacy modifiers remain provisional.
type ReflexAugmentation struct {
	Reaction, Dice, Quickness int
	Issues                    []string
}

func (ch *Character) ReflexAugmentation() ReflexAugmentation {
	var r ReflexAugmentation
	if ch.Shapeshifter != nil {
		return r
	}
	type rating struct{ n, count int }
	var wired, boosted, move, enhancer, synaptic, articulation rating
	var vcr, trigger, adrenal, thyroid int
	for _, p := range ch.Cyberware {
		id := p.CatalogID
		n := p.Count()
		if n < 1 {
			continue
		}
		switch {
		case id == 4075:
			wired.n = 1
			wired.count += n
		case id == 4077 || id == 4079:
			wired.n = 2
			wired.count += n
		case id == 4080 || id == 4082:
			wired.n = 3
			wired.count += n
		case id >= 3925 && id <= 3927:
			boosted.n = id - 3924
			boosted.count += n
		case id >= 3986 && id <= 3989:
			move.n = id - 3985
			move.count += n
		case id >= 4004 && id <= 4009:
			enhancer.n += (id - 4003) * n
			enhancer.count += n
		case id >= 4619 && id <= 4621:
			vcr += n
		case id == 4076 || id == 4078 || id == 4081:
			trigger += n
		default:
			a, b := totalMods([]Possession{p}, reMod), totalMods([]Possession{p}, reInit)
			r.Reaction += a
			r.Dice += b
			if a != 0 || b != 0 {
				r.Issues = append(r.Issues, "Legacy reflex modifier requires compatibility review: "+p.Name)
			}
		}
	}
	for _, p := range ch.Bioware {
		n := p.Count()
		if n < 1 {
			continue
		}
		switch p.CatalogID {
		case 4744, 4745:
			synaptic.n = p.CatalogID - 4743
			synaptic.count += n
		case 4678:
			articulation.count += n
		case 4671, 4672:
			adrenal += n
		case 4707:
			thyroid += n
		}
	}
	for _, v := range []struct {
		name  string
		count int
	}{{"Wired reflexes", wired.count}, {"Boosted reflexes", boosted.count}, {"Move-by-wire", move.count}, {"Synaptic accelerator", synaptic.count}, {"Enhanced articulation", articulation.count}} {
		if v.count > 1 {
			r.Issues = append(r.Issues, v.name+": duplicate ratings require review")
		}
	}
	conflict := false
	if move.count > 0 && (wired.count+boosted.count+enhancer.count+synaptic.count+articulation.count+vcr+trigger+adrenal+thyroid > 0 || r.Reaction != 0 || r.Dice != 0) {
		r.Issues = append(r.Issues, "Move-by-wire is incompatible with other reflex systems, reflex triggers and Reaction/Initiative-boosting bioware")
		conflict = true
	}
	if boosted.count > 0 && (wired.count > 0 || vcr > 0) {
		r.Issues = append(r.Issues, "Boosted reflexes are incompatible with wired reflexes and vehicle control rigs")
		conflict = true
	}
	if wired.count > 0 && synaptic.count > 0 {
		r.Issues = append(r.Issues, "Synaptic accelerator is incompatible with wired reflexes")
		conflict = true
	}
	if enhancer.n > 6 {
		r.Issues = append(r.Issues, "Reaction enhancer total exceeds six points")
		enhancer.n = 0
	}
	if trigger > 0 && wired.count == 0 {
		r.Issues = append(r.Issues, "Reflex trigger requires wired reflexes")
	}
	bio := ch.BiologicalAugmentation()
	r.Reaction += bio.Thyroid + 2*bio.Adrenal
	if conflict {
		return r
	} // do not add unsupported combined known-system bonuses
	if wired.count == 1 {
		level, err := ch.wiredLevel()
		if err != nil {
			r.Issues = append(r.Issues, err.Error())
			level = wired.n // invalid saved state cannot switch hardware off
		}
		r.Reaction += 2 * level
		r.Dice += level
	}
	if boosted.count == 1 {
		r.Reaction += boosted.n - 1
		r.Dice += 1
		if boosted.n == 3 {
			r.Dice++
		}
	}
	if move.count == 1 {
		r.Reaction += 2 * move.n
		r.Dice += move.n
		r.Quickness = move.n
	}
	if synaptic.count == 1 {
		r.Dice += synaptic.n
	}
	r.Reaction += enhancer.n
	if articulation.count == 1 {
		// Compare reaction with and without enhanced limb Quickness; natural
		// muscular enhancements remain unchanged. Avoid recursive derived calls.
		if ch.articulationApplies() {
			r.Reaction++
		}
	}
	return r
}
func (ch *Character) articulationApplies() bool {
	p := ch.PhysicalAugmentation()
	n, delta := 0, 0
	for _, l := range p.Limbs {
		if l.Name != "Natural" {
			n++
		}
		if l.Replacement {
			delta += max(0, l.Quickness-4)
		}
	}
	if n > 2 {
		return false
	}
	// Compare unenhanced limb average and actual average, then Reaction floors.
	total := 0
	for _, l := range p.Limbs {
		total += l.Quickness
	}
	i := ch.BiologicalNaturalAttribute("Intelligence")
	return (total/4+i)/2 == ((total-delta)/4+i)/2
}
func (ch *Character) ReflexAugmentationSummary() string {
	r := ch.ReflexAugmentation()
	if r.Reaction == 0 && r.Dice == 0 && r.Quickness == 0 && len(r.Issues) == 0 {
		return ""
	}
	s := fmt.Sprintf("Physical reflex augmentation: Reaction +%d; Initiative +%dD6; Quickness +%d", r.Reaction, r.Dice, r.Quickness)
	if len(r.Issues) > 0 {
		s += " (review validation findings)"
	}
	return s
}
