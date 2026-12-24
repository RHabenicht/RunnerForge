package srcapp

import (
	"math"
	"strings"
)

// Man & Machine pp. 44–45; an empty grade retains stored/imported costs.
func (p Possession) CyberGrade() (essenceFactor, priceFactor float64, valid bool) {
	grade := strings.ToLower(strings.TrimSpace(p.Grade))
	used := strings.HasPrefix(grade, "used ")
	grade = strings.TrimPrefix(grade, "used ")
	switch grade {
	case "", "basic", "standard":
		essenceFactor = 1
		priceFactor = 1
	case "alpha":
		essenceFactor = .8
		priceFactor = 2
	case "beta":
		essenceFactor = .6
		priceFactor = 4
	case "delta":
		essenceFactor = .5
		priceFactor = 8
	default:
		return 1, 1, false
	}
	if used {
		if grade == "delta" {
			return 1, 1, false
		}
		priceFactor *= .5
	}
	return essenceFactor, priceFactor, true
}
func (p Possession) ChargedEssence() float64 {
	factor, _, _ := p.CyberGrade()
	cost := p.EssenceCost
	if factor != 1 && cost > 0 {
		cost = math.Max(.01, math.Ceil(cost*factor*100-1e-9)/100)
	}
	return cost * float64(p.Count())
}

func (ch *Character) CyberwareEssence(p Possession) float64 {
	cost := p.ChargedEssence()
	if p.torsoAssistedEntry() {
		if full, ok := p.LimbInstalledEssence(); ok {
			cost = gradedEssence(p, full)
		}
	}
	if ch.validSingleEye(p) {
		cost = gradedEssence(p, .1)
	}
	if h, ok := ch.sensoryHostFor(p); ok && p.validSensoryAccessory(h) {
		cost = gradedEssence(p, sensoryBase(p, h.SingleEye))
		if ch.sensoryExempt(p, h) {
			cost = 0
		}
	}
	if installed, ok := ch.limbAccessoryCharge(p); ok {
		cost = installed
	}
	if p.naturalTissueCyberware() && ch.NaturalTissueFactor() != 1 {
		cost = gradedEssence(p, p.EssenceCost*ch.NaturalTissueFactor())
	}
	if ch.Ghoul != nil {
		cost *= 2
	}
	return cost
}
func (p Possession) ChargedUnitCost() int {
	if p.UnitCost == nil {
		return 0
	}
	factor := 1.0
	if p.Grade != "" {
		_, factor, _ = p.CyberGrade()
	}
	return int(math.Ceil(float64(*p.UnitCost) * factor))
}
func (ch *Character) BioIndex() float64 {
	total := 0.0
	for _, p := range ch.Bioware {
		if p.BioIndex != nil {
			total += p.ChargedBioIndex()
		}
	}
	return total
}
func (ch *Character) AugmentationIssues() []string {
	var issues []string
	for _, p := range ch.Cyberware {
		_, _, valid := p.CyberGrade()
		if (p.CatalogID == 4343 || p.CatalogID == 4346 || p.CatalogID == 4347) && implantGrade(p.Grade) != "basic" {
			issues = append(issues, "Hook hands and peg legs are available only in standard grade: "+p.Name)
		}
		if !valid {
			issues = append(issues, "Unknown or unavailable cyberware grade: "+p.Name)
		}
		if !ch.Career && (strings.Contains(strings.ToLower(p.Grade), "beta") || strings.Contains(strings.ToLower(p.Grade), "delta")) {
			issues = append(issues, "Beta/delta cyberware is unavailable at standard character creation: "+p.Name)
		}
		if p.EssenceUnresolved {
			issues = append(issues, "Essence cost requires review: "+p.Name)
		}
		if p.EssenceCost < 0 {
			issues = append(issues, "Negative Essence cost: "+p.Name)
		}
	}
	for _, p := range ch.Bioware {
		if p.naturalTissueBioware() && ch.NaturalTissueFactor() != 1 {
			issues = append(issues, "Natural-tissue bioware Bio Index requires review: "+p.Name)
		}
		if p.BioIndex == nil {
			issues = append(issues, "Bio Index not set: "+p.Name)
		} else if *p.BioIndex < 0 {
			issues = append(issues, "Negative Bio Index: "+p.Name)
		}
	}
	issues = append(issues, ch.BiowareQualityIssues()...)
	issues = append(issues, ch.BiowareCompatibilityIssues()...)
	return issues
}
