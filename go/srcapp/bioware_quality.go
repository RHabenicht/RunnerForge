package srcapp

import (
	"fmt"
	"strings"
)

// Man & Machine pp. 62–63, 77–78. Catalog values for intrinsically
// cultured implants already include their specialized price and Bio Index.
func (p Possession) IntrinsicCultured() bool { return p.CatalogID >= 4726 && p.CatalogID <= 4749 }
func (p Possession) basicBioware() bool {
	return (p.CatalogID >= 4671 && p.CatalogID <= 4723) || (p.CatalogID >= 4750 && p.CatalogID <= 4756)
}
func (p Possession) BiowareQualityFactors() (price, index float64, valid bool) {
	mode := strings.ToLower(strings.TrimSpace(p.BioQuality))
	switch mode {
	case "", "catalog", "catalogue": // legacy saved-character spelling remains accepted
		return 1, 1, true
	case "basic":
		return 1, 1, p.basicBioware()
	case "cultured":
		if p.IntrinsicCultured() {
			return 1, 1, true
		}
		if p.basicBioware() {
			return 4, .75, true
		}
	case "used":
		// Cosmetic treatments are not assumed transplantable.
		if p.CatalogID >= 4671 && p.CatalogID <= 4723 {
			return .6, 1, true
		}
	}
	return 1, 1, false
}

// BioQualityDisplay preserves compatibility with old saves while using US spelling.
func (p Possession) BioQualityDisplay() string {
	if strings.EqualFold(strings.TrimSpace(p.BioQuality), "catalogue") || strings.EqualFold(strings.TrimSpace(p.BioQuality), "catalog") {
		return "Catalog"
	}
	return p.BioQuality
}
func (p Possession) IsCulturedBioware() bool {
	return p.IntrinsicCultured() || (p.basicBioware() && strings.EqualFold(strings.TrimSpace(p.BioQuality), "cultured"))
}
func (p Possession) ChargedBioIndex() float64 {
	if p.BioIndex == nil {
		return 0
	}
	_, factor, _ := p.BiowareQualityFactors()
	return *p.BioIndex * factor * float64(p.Count())
}
func (ch *Character) EssenceIndex() float64 { return ch.Essence() + 3 }
func (ch *Character) BiowareQualityIssues() []string {
	var issues []string
	for _, p := range ch.Bioware {
		if _, _, ok := p.BiowareQualityFactors(); !ok {
			issues = append(issues, "Bioware quality is not supported for this catalog entry: "+p.Name)
		}
		if p.IsCulturedBioware() && !ch.Career {
			issues = append(issues, "Cultured bioware at creation requires GM review (M&M recommends against it): "+p.Name)
		}
		if strings.EqualFold(strings.TrimSpace(p.BioQuality), "used") {
			message := "Used bioware: verify transplantability"
			if ch.StressRules {
				message += "; one permanent Stress point per implant"
			}
			issues = append(issues, message+": "+p.Name)
		}
	}
	if ch.BioIndex() > 9+1e-9 {
		issues = append(issues, "Bio Index exceeds absolute maximum of 9 (fatal under M&M rules)")
	}
	if ch.BioIndex() >= ch.EssenceIndex()-1e-9 {
		issues = append(issues, fmt.Sprintf("Bio Index %.3g meets/exceeds Essence Index %.3g; review excessive-bioware drawbacks", ch.BioIndex(), ch.EssenceIndex()))
	}
	return issues
}

// Explicit incompatible implant pairs from M&M pp.63–78. Do not infer
// compatibility from display names or silently remove purchases.
func (ch *Character) BiowareCompatibilityIssues() []string {
	has := func(ps []Possession, lo, hi int) bool {
		for _, p := range ps {
			if p.Count() > 0 && p.CatalogID >= lo && p.CatalogID <= hi {
				return true
			}
		}
		return false
	}
	b := func(lo, hi int) bool { return has(ch.Bioware, lo, hi) }
	c := func(lo, hi int) bool { return has(ch.Cyberware, lo, hi) }
	var issues []string
	add := func(conflict bool, s string) {
		if conflict {
			issues = append(issues, s)
		}
	}
	eyes := c(4181, 4181) || c(4187, 4209) || c(4214, 4217) || c(4220, 4235)
	add(b(4673, 4673) && eyes, "Cat's eyes are incompatible with cybereyes and retinal modifications")
	add(b(4692, 4692) && (c(4181, 4181) || c(4191, 4191)), "Nictitating membranes are incompatible with cybereyes and flare compensation")
	add(b(4677, 4677) && c(3968, 3977), "Digestive expansion is incompatible with ingested toxin filtration")
	add(b(4679, 4681) && c(3983, 3983), "Extended volume is incompatible with internal air tanks")
	add(b(4720, 4723) && (c(3948, 3957) || c(3933, 3933)), "Tracheal filters are incompatible with air filtration and cybergills")
	add(b(4682, 4682) && (b(4671, 4672) || b(4707, 4707)), "Metabolic arrester is incompatible with adrenal pumps and suprathyroid glands")
	add((b(4750, 4750) || b(4755, 4755)) && c(3934, 3939), "Chloroplast/sensitive skin is incompatible with dermal plating and sheathing")
	add(b(4756, 4756) && c(3937, 3939), "Skin pigmentation is incompatible with dermal sheathing")
	add(b(4741, 4742) && c(4019, 4045), "Reflex recorders are incompatible with skillwires")
	return issues
}
