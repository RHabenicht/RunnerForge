package srcapp

import (
	"fmt"
	"math"
	"strings"
)

// SR3 pp. 61, 299–300; Man & Machine pp. 44–45.
// The stored price and Essence remain the full, ungraded pair/item values.
func (p Possession) SensoryHost() bool { return p.CatalogID == 4181 || p.CatalogID == 4168 }
func (p Possession) sensoryAccessory(host Possession) bool {
	if host.CatalogID == 4168 {
		return p.CatalogID >= 4166 && p.CatalogID <= 4179 && p.CatalogID != 4168
	}
	if host.CatalogID == 4181 {
		return p.CatalogID == 4180 || (p.CatalogID >= 4187 && p.CatalogID <= 4209) || (p.CatalogID >= 4214 && p.CatalogID <= 4235)
	}
	return false
}
func (p Possession) singleEyeDiscount() bool {
	switch p.CatalogID {
	case 4207, 4214, 4227:
		return true
	}
	return false
}
func (p Possession) restrictedEyeAccessory() bool {
	id := p.CatalogID
	return id == 4189 || id == 4192 || (id >= 4194 && id <= 4203) || id == 4206 || id == 4217
}
func (ch *Character) uniqueHost(id string) (Possession, bool) {
	key := implantKey(id)
	if key == "" {
		return Possession{}, false
	}
	var host Possession
	count := 0
	for _, p := range ch.Cyberware {
		if implantKey(p.InstallID) == key {
			host = p
			count++
		}
	}
	return host, count == 1 && host.Count() == 1 && implantKey(host.InstalledIn) == ""
}
func (ch *Character) sensoryHostFor(p Possession) (Possession, bool) {
	h, ok := ch.uniqueHost(p.InstalledIn)
	return h, ok && h.SensoryHost()
}
func (p Possession) validSensoryAccessory(h Possession) bool {
	_, _, a := p.CyberGrade()
	_, _, b := h.CyberGrade()
	return a && b && implantGrade(p.Grade) == implantGrade(h.Grade) && p.sensoryAccessory(h) && p.Count() > 0 && !p.EssenceUnresolved && p.EssenceCost >= 0 && !math.IsNaN(p.EssenceCost) && !math.IsInf(p.EssenceCost, 0) && p.InstallID == "" && !p.SingleEye
}
func sensoryBase(p Possession, single bool) float64 {
	cost := p.EssenceCost
	if p.CatalogID == 4181 && p.SingleEye {
		cost = .1
	}
	if single && p.singleEyeDiscount() {
		cost *= .75
	}
	return cost
}
func gradedEssence(p Possession, base float64) float64 {
	f, _, _ := p.CyberGrade()
	if base > 0 {
		return math.Max(.01, math.Ceil(base*f*100-1e-9)/100) * float64(p.Count())
	}
	return base * float64(p.Count())
}

type SensoryCapacityRow struct {
	ID, Name                 string
	Allowance, Exempt, Total float64
	Limit                    float64 // zero means no numerical limit asserted by this implementation
	Unresolved               bool
}

func (ch *Character) SensoryCapacityReport() ([]SensoryCapacityRow, []string) {
	var rows []SensoryCapacityRow
	var issues []string
	for _, h := range ch.Cyberware {
		if !h.SensoryHost() || implantKey(h.InstallID) == "" {
			continue
		}
		row := SensoryCapacityRow{ID: h.InstallID, Name: h.Name, Allowance: .5}
		if h.CatalogID == 4181 {
			if h.SingleEye {
				row.Allowance = .25
			} else {
				row.Limit = 1.2
			}
		}
		_, _, gradeOK := h.CyberGrade()
		if _, ok := ch.uniqueHost(h.InstallID); !ok || !gradeOK || (h.SingleEye && h.CatalogID != 4181) {
			issues = append(issues, "Invalid or duplicate sensory host: "+h.InstallID)
			row.Unresolved = true
			rows = append(rows, row)
			continue
		}
		restricted := 0
		for _, p := range ch.Cyberware {
			if implantKey(p.InstalledIn) != implantKey(h.InstallID) {
				continue
			}
			if !p.validSensoryAccessory(h) {
				issues = append(issues, "Invalid sensory accessory or mismatched grade: "+p.Name)
				row.Unresolved = true
				continue
			}
			charge := gradedEssence(p, sensoryBase(p, h.SingleEye))
			row.Total += charge
			if p.EssenceFree {
				row.Exempt += charge
			}
			if h.CatalogID == 4181 && p.restrictedEyeAccessory() {
				restricted += p.Count()
			}
		}
		if row.Exempt > row.Allowance+1e-9 {
			row.Unresolved = true
			issues = append(issues, fmt.Sprintf("Sensory host %s exceeds free Essence allowance: %.2f / %.2f", h.InstallID, row.Exempt, row.Allowance))
		}
		if row.Limit > 0 && row.Total > row.Limit+1e-9 {
			row.Unresolved = true
			issues = append(issues, fmt.Sprintf("Cybereye host %s exceeds modification limit: %.2f / %.2f", h.InstallID, row.Total, row.Limit))
		}
		maxRestricted := 2
		if h.SingleEye {
			maxRestricted = 1
		}
		if restricted > maxRestricted {
			row.Unresolved = true
			issues = append(issues, "Too many laser, opticam or weapon accessories for cybereye host: "+h.InstallID)
		} else if restricted == 2 {
			issues = append(issues, "Verify restricted accessories occupy separate eyes: "+h.InstallID)
		}
		rows = append(rows, row)
	}
	for _, p := range ch.Cyberware {
		if p.SingleEye && (p.CatalogID != 4181 || p.Count() != 1 || implantKey(p.InstallID) == "") {
			issues = append(issues, "Single-eye configuration requires one identified cybereye host: "+p.Name)
		}
		if p.EssenceFree {
			if _, ok := ch.sensoryHostFor(p); !ok {
				issues = append(issues, "Free Essence selection requires a sensory host: "+p.Name)
			}
		}
	}
	return rows, issues
}
func (ch *Character) SensoryCapacities() []SensoryCapacityRow {
	r, _ := ch.SensoryCapacityReport()
	return r
}
func (ch *Character) sensoryExempt(p Possession, h Possession) bool {
	if !p.EssenceFree {
		return false
	}
	for _, r := range ch.SensoryCapacities() {
		if implantKey(r.ID) == implantKey(h.InstallID) {
			return !r.Unresolved
		}
	}
	return false
}
func (ch *Character) validSingleEye(p Possession) bool {
	_, ok := ch.uniqueHost(p.InstallID)
	_, _, gradeOK := p.CyberGrade()
	return p.CatalogID == 4181 && p.SingleEye && ok && gradeOK
}
func (ch *Character) CyberwareUnitCost(p Possession) int {
	if p.UnitCost == nil {
		return 0
	}
	// NSRCG .sr3 rows contain the actual historic purchase totals (including
	// any original grade/installation charges). Do not re-discount them when
	// an exact legacy pair is assigned to its two anatomical positions.
	if ch.LegacyText != "" && strings.Contains(p.Raw, "~") && !strings.HasPrefix(p.Raw, "{") {
		return p.ChargedUnitCost()
	}
	_, f, _ := p.CyberGrade()
	if ch.validSingleEye(p) {
		f *= .6
	}
	if h, ok := ch.sensoryHostFor(p); ok && ch.validSingleEye(h) && p.validSensoryAccessory(h) && p.singleEyeDiscount() {
		f *= .75
	}
	f *= ch.limbEnhancementPriceFactor(p)
	// SR3 p.303: synthetic-limb modifications cost 50% more.
	// The printed replacement-modification entries already use 10% of the
	// corresponding synthetic or obvious host price (M&M p.39).
	if h, ok := ch.uniqueHost(p.InstalledIn); ok && h.syntheticLimb() && !p.replacementModification() {
		if _, limbHost := h.ImplantCapacity(); limbHost {
			f *= 1.5
		}
	}

	if p.DNIAdapted && p.CanPurchaseDNIAdaptation() {
		f *= 1.5
	}
	if h, ok := ch.uniqueHost(p.InstalledIn); ok && p.validPartialStrength(h) {
		if _, valid := ch.limbAccessoryCharge(p); valid {
			f *= h.partialStrengthPriceFactor()
		}
	}
	if p.naturalTissueCyberware() {
		f *= ch.NaturalTissueFactor()
	}
	return int(math.Ceil(float64(*p.UnitCost)*f - 1e-9))
}
