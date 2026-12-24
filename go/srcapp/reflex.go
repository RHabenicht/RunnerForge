package srcapp

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// SR3 pp.300–303; M&M pp.30,66,74,77. Physical mode only, installed
// active reflex systems. Unknown legacy modifiers remain provisional.
type ReflexAugmentation struct {
	Reaction, Dice, Quickness int
	Issues                    []string
}

func (ch *Character) technologicalReflexAugmentation() ReflexAugmentation {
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

// SR3 p.169: each level adds +2 Reaction and +1 initiative die. The
// catalogue stores three distinct powers, not a repeatable rating-1 power.
var improvedReflexesName = regexp.MustCompile(`(?i)^(?:imp\.?|improved)\s+reflexes(?:\s+(?:level|lev\.?)\s*|\s*)([123])?$`)

func improvedReflexesLevel(p Possession) (int, bool) {
	if p.CatalogID >= 4838 && p.CatalogID <= 4840 {
		return p.CatalogID - 4837, true
	}
	// Legacy/manual possessions may not carry the current catalogue ID.
	match := improvedReflexesName.FindStringSubmatch(strings.TrimSpace(p.Name))
	if match == nil {
		return 0, false
	}
	if match[1] != "" {
		n, _ := strconv.Atoi(match[1])
		return n, true
	}
	return p.Rating, true
}

func (ch *Character) adeptReflexAugmentation() ReflexAugmentation {
	var r ReflexAugmentation
	level, count := 0, 0
	for _, p := range ch.AdeptPowers {
		n, ok := improvedReflexesLevel(p)
		if !ok {
			continue
		}
		if n < 1 || n > 3 || p.Count() < 1 {
			r.Issues = append(r.Issues, "Improved Reflexes requires level 1, 2 or 3 and quantity 1")
			continue
		}
		count += p.Count()
		level = max(level, n)
	}
	if count > 1 {
		r.Issues = append(r.Issues, "Improved Reflexes: select only one level; levels do not stack")
	}
	if count > 0 && ch.MagicChoice() == "Adept" && ch.Magic() > 0 {
		r.Reaction, r.Dice = 2*level, level
	}
	return r
}

func (ch *Character) ReflexAugmentation() ReflexAugmentation {
	r := ch.technologicalReflexAugmentation()
	a := ch.adeptReflexAugmentation()
	r.Issues = append(r.Issues, a.Issues...)
	if !ch.AdeptPowersActive() || a.Dice == 0 {
		return r
	}
	if r.Reaction != 0 || r.Dice != 0 || r.Quickness != 0 {
		// M&M p.79 specifically permits reflex-boosting bioware with magic,
		// taking the higher bonus instead of adding them. Cyberware is still
		// restricted by the core Improved Reflexes rule.
		withoutBio := *ch
		withoutBio.Bioware = nil
		tech := withoutBio.technologicalReflexAugmentation()
		if tech.Reaction == 0 && tech.Dice == 0 && tech.Quickness == 0 {
			r.Reaction = max(r.Reaction, a.Reaction)
			r.Dice = max(r.Dice, a.Dice)
			return r
		}
		// Preserve the existing technological profile on an invalid combined
		// loadout; explicitly flag the conflict rather than stacking bonuses.
		r.Issues = append(r.Issues, "Improved Reflexes cannot combine with other Reaction or Initiative enhancements (SR3 p.169)")
		return r
	}
	r.Reaction += a.Reaction
	r.Dice += a.Dice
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
