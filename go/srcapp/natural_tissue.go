package srcapp

import (
	"math"
	"strings"
)

// M&M p.32: full replacement saves 10%, partial replacement 5%. Only
// identified nonoverlapping anatomical limb purchases qualify. Torso/skull,
// paired purchases and nonstandard prostheses are not automatically counted.
func (ch *Character) NaturalTissueFactor() float64 {
	if ch.Shapeshifter != nil {
		return 1
	}
	slots := map[string][]Possession{}
	for _, p := range ch.Cyberware {
		if p.ValidLimbPosition(p.LimbPosition) {
			slots[p.LimbPosition] = append(slots[p.LimbPosition], p)
		}
	}
	units := 0
	for _, ps := range slots {
		if len(ps) != 1 {
			continue
		}
		p := ps[0]
		if _, ok := ch.uniqueHost(p.InstallID); !ok {
			continue
		}
		if _, ok := p.ImplantCapacity(); !ok {
			continue
		}
		if p.fullLimb() {
			units += 2
		} else {
			units++
		}
	}
	return float64(20-units) / 20
}
func (p Possession) naturalTissueCyberware() bool {
	id := p.CatalogID
	return (id >= 3920 && id <= 3924) || (id >= 3934 && id <= 3939) || (id >= 3990 && id <= 3993)
}
func (p Possession) naturalTissueBioware() bool {
	id := p.CatalogID
	return (id >= 4683 && id <= 4690) || (id >= 4693 && id <= 4695)
}
func (ch *Character) BiowareUnitCost(p Possession) int {
	if p.UnitCost == nil {
		return 0
	}
	f, _, _ := p.BiowareQualityFactors()
	if p.naturalTissueBioware() && !(ch.LegacyText != "" && strings.Contains(p.Raw, "~") && !strings.HasPrefix(p.Raw, "{")) {
		f *= ch.NaturalTissueFactor()
	}
	return int(math.Ceil(float64(*p.UnitCost)*f - 1e-9))
}
