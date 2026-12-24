package srcapp

import (
	"fmt"
	"math"
)

// M&M pp. 62–63, 64, 69, 72, 78. Purchased attributes are stored separately
// from permanent natural biological changes and temporary activation effects.
type BiologicalAugmentation struct {
	Thyroid, Cerebral, Adrenal int
	Issues                     []string
}

func (ch *Character) BiologicalAugmentation() BiologicalAugmentation {
	var r BiologicalAugmentation
	if ch.Shapeshifter != nil {
		return r
	}
	var thyroid, cerebral, pump, arrester, move int
	for _, p := range ch.Cyberware {
		if p.Count() > 0 && p.CatalogID >= 3986 && p.CatalogID <= 3989 {
			move += p.Count()
		}
	}
	for _, p := range ch.Bioware {
		if p.Count() < 1 {
			continue
		}
		switch p.CatalogID {
		case 4707:
			thyroid += p.Count()
		case 4726, 4727:
			cerebral += p.Count()
			r.Cerebral = p.CatalogID - 4725
		case 4671, 4672:
			pump += p.Count()
			if p.AdrenalActive {
				r.Adrenal = p.CatalogID - 4670
			}
		case 4682:
			arrester += p.Count()
		default:
			if p.AdrenalActive {
				r.Issues = append(r.Issues, "Activation recorded on non-adrenal bioware: "+p.Name)
			}
		}
	}
	if thyroid == 1 && move == 0 && arrester == 0 {
		r.Thyroid = 1
	}
	if thyroid > 1 {
		r.Issues = append(r.Issues, "Duplicate suprathyroid glands")
	}
	if cerebral > 1 {
		r.Cerebral = 0
		r.Issues = append(r.Issues, "Duplicate cerebral boosters")
	}
	if pump > 1 {
		r.Adrenal = 0
		r.Issues = append(r.Issues, "Duplicate adrenal pumps")
	}
	if move > 0 || arrester > 0 {
		r.Adrenal = 0
	}
	if !ch.Career && r.Adrenal > 0 {
		r.Adrenal = 0
		r.Issues = append(r.Issues, "Adrenal pump activation is only available in career mode")
	}
	return r
}

// Natural bioware bonuses count for career improvement; no temporary adrenal
// bonus or cybernetic muscle replacement participates in advancement pricing.
func (ch *Character) BiologicalNaturalAttribute(name string) int {
	return ch.biologicalNaturalAttributeWithoutAdept(name) + ch.AdeptPhysicalAttributeBonus(name)
}

func (ch *Character) biologicalNaturalAttributeWithoutAdept(name string) int {
	n := ch.EffectiveAttribute(name)
	r := ch.BiologicalAugmentation()
	if ch.Shapeshifter != nil {
		return n
	}
	if name == "Intelligence" {
		return n + r.Cerebral
	}
	if physicalAttribute(name) {
		n += r.Thyroid
	}
	if name == "Quickness" || name == "Strength" {
		for _, p := range ch.Cyberware {
			if _, known := muscleReplacementLevel(p); known && p.Count() > 0 {
				return n
			}
		}
		s, q, _ := ch.naturalMuscleBonuses()
		if name == "Quickness" {
			n += q
		} else {
			n += s
		}
	}
	return n
}

func (ch *Character) BiologicalAugmentationSummary() string {
	r := ch.BiologicalAugmentation()
	if r.Thyroid+r.Cerebral+r.Adrenal == 0 && len(r.Issues) == 0 {
		return ""
	}
	return fmt.Sprintf("Biological attributes: suprathyroid +%d Body/Quickness/Strength and direct Reaction; cerebral booster +%d Intelligence; active adrenal pump +%d Quickness, +%d Strength, +%d Willpower, +%d direct Reaction (temporary). Intelligence-linked Task Pool: %d.", r.Thyroid, r.Cerebral, r.Adrenal, 2*r.Adrenal, r.Adrenal, 2*r.Adrenal, max(0, r.Cerebral-1))
}

// M&M pp. 69–70, 78. Display recurring and healing effects separately from
// historic lifestyle purchases; do not reprice already-paid periods.
type BiowareBurden struct {
	LifestylePercent, HealingTargetModifier, Overflow, ExcessResistanceDice, ExcessHealingDice int
	Overstressed, Provisional                                                                  bool
}

func (ch *Character) BiowareBurden() BiowareBurden {
	var r BiowareBurden
	r.Overflow = ch.BiologicalNaturalAttribute("Body")
	total, healing := ch.BioIndex(), 0.0
	symCount, symLevel, digest := 0, 0, 0
	for _, p := range ch.Bioware {
		if p.Count() < 1 {
			continue
		}
		if p.BioIndex == nil || *p.BioIndex < 0 {
			r.Provisional = true
			continue
		}
		switch {
		case p.CatalogID >= 4708 && p.CatalogID <= 4710:
			symCount += p.Count()
			symLevel = p.CatalogID - 4707
		default:
			healing += p.ChargedBioIndex()
		}
		if p.CatalogID == 4677 {
			digest += p.Count()
		}
	}
	r.LifestylePercent = 40 * ch.BiologicalAugmentation().Thyroid
	if symCount == 1 {
		r.LifestylePercent += 20 * symLevel
	} else if symCount > 1 {
		r.Provisional = true
	}
	if digest == 1 {
		r.LifestylePercent -= 20
	} else if digest > 1 {
		r.Provisional = true
	}
	r.HealingTargetModifier = int(math.Ceil(max(0, healing)/2 - 1e-9))
	excess := max(0, total-ch.EssenceIndex())
	r.Overstressed = excess > 1e-9
	if r.Overstressed {
		r.Overflow = max(0, r.Overflow-int(math.Ceil(excess-1e-9)))
		r.ExcessResistanceDice = int(math.Ceil(excess/2 - 1e-9))
		r.ExcessHealingDice = r.ExcessResistanceDice
	}
	return r
}
func (ch *Character) BiowareBurdenSummary() string {
	if len(ch.Bioware) == 0 {
		return ""
	}
	r := ch.BiowareBurden()
	s := fmt.Sprintf("Bioware burden (undamaged): healing TN +%d; physical overflow %d boxes; excessive-bioware resistance dice -%d and healing dice -%d; recurring lifestyle adjustment %+d%% (advisory; existing purchases unchanged).", r.HealingTargetModifier, r.Overflow, r.ExcessResistanceDice, r.ExcessHealingDice, r.LifestylePercent)
	if r.Overstressed && ch.StressRules {
		s += " System overstress: all bioware treated as Light Stress."
	}
	if r.Provisional {
		s += " Provisional: unresolved implants or duplicate lifestyle modifiers."
	}
	return s
}
