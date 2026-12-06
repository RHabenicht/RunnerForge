package srcapp

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// SR3 pp. 273–274. Seattle/UCAS classifications are not universal law.
type LegalityCode struct {
	Raw                                string
	Known, Restricted, PermitAvailable bool
	Restriction                        int
	Category, Classification           string
}

var legalityPattern = regexp.MustCompile(`^([1-9][0-9]*)\s*(P?)\s*[-–—]\s*([A-Z])$`)
var legalityCategories = map[string]string{
	"A": "Small blade", "B": "Large blade", "C": "Blunt weapon", "D": "Projectile", "E": "Pistol", "F": "Rifle", "G": "Automatic weapon", "H": "Heavy weapon", "J": "Explosives", "K": "Military weapon", "L": "Military armor", "M": "Military ammunition", "N": "Class A cyberware", "Q": "Class B cyberware", "R": "Class C cyberware", "S": "Class D Matrix", "T": "Class E magic", "U": "Class A equipment", "V": "Class B equipment", "W": "Class C equipment", "X": "Class A controlled substance", "Y": "Class B controlled substance", "Z": "Class C controlled substance",
}

func ParseLegality(raw string) LegalityCode {
	s := strings.ToUpper(strings.TrimSpace(raw))
	v := LegalityCode{Raw: strings.TrimSpace(raw)}
	if s == "LEGAL" {
		v.Known = true
		return v
	}
	m := legalityPattern.FindStringSubmatch(s)
	if m == nil {
		return v
	}
	n, err := strconv.Atoi(m[1])
	category, ok := legalityCategories[m[3]]
	if err != nil || !ok {
		return v
	}
	v.Known = true
	v.Restricted = true
	v.PermitAvailable = m[2] == "P"
	v.Restriction = n
	v.Category = m[3]
	v.Classification = category
	return v
}

// Individually checked corrections, Man & Machine pp. 36, 38–39.
var verifiedLegality = map[int]string{4417: "4P-R", 4428: "Legal", 4429: "Legal", 4430: "5P-Q"}

func (p Possession) EquipmentLegality() LegalityCode {
	if raw, ok := verifiedLegality[p.CatalogID]; ok {
		return ParseLegality(raw)
	}
	i, ok := eligibilityItem(p.CatalogID)
	if !ok {
		return LegalityCode{}
	}
	var found LegalityCode
	for _, k := range []string{"LegalCode", "Legality", "Legal"} {
		raw := strings.TrimSpace(fmt.Sprint(i.Fields[k]))
		if raw == "" || raw == "<nil>" {
			continue
		}
		v := ParseLegality(raw)
		if found.Raw != "" && (!found.Known || !v.Known || found.Restricted != v.Restricted || found.Restriction != v.Restriction || found.Category != v.Category || found.PermitAvailable != v.PermitAvailable) {
			return LegalityCode{Raw: found.Raw + " / " + raw}
		}
		found = v
	}
	return found
}

type LegalityReviewRow struct {
	Name, Group, Code, Classification, Permit string
	Quantity                                  int
	PossessionFee, TransportFee               int64
	HasEstimate                               bool
}

func (ch *Character) EquipmentLegalityReview() []LegalityReviewRow {
	var out []LegalityReviewRow
	for _, g := range []string{"Gear", "Cyberware", "Bioware", "Vehicles", "Cyberdecks", "Magic gear"} {
		for _, p := range *ch.Possessions(g) {
			if p.Count() < 1 {
				continue
			}
			c := p.EquipmentLegality()
			if c.Known && !c.Restricted {
				continue
			}
			row := LegalityReviewRow{Name: p.Name, Group: g, Code: c.Raw, Quantity: p.Count(), Classification: c.Classification}
			if !c.Known {
				row.Classification = "Unverified — source/GM review"
				row.Permit = "Unknown"
				if row.Code == "" {
					row.Code = "Not recorded"
				}
			} else if !c.PermitAvailable {
				row.Permit = "No P designation"
			} else {
				row.Permit = "Available in principle; approval required"
				if p.UnitCost != nil && *p.UnitCost >= 0 && *p.UnitCost <= 1000000000 && p.Count() <= 1000000 {
					price := p.ChargedUnitCost()
					if g == "Cyberware" {
						price = ch.CyberwareUnitCost(p)
					} else if g == "Bioware" {
						price = ch.BiowareUnitCost(p)
					}
					if price >= 0 {
						total := float64(price) * float64(p.Count())
						row.HasEstimate = true
						row.PossessionFee = int64(math.Ceil(total * .05))
						row.TransportFee = int64(math.Ceil(total * .10))
					}
				}
			}
			out = append(out, row)
		}
	}
	return out
}
func (ch *Character) EquipmentLegalitySummary() string {
	restricted, permit, unknown := 0, 0, 0
	for _, r := range ch.EquipmentLegalityReview() {
		if r.Permit == "Unknown" {
			unknown += r.Quantity
		} else {
			restricted += r.Quantity
			if r.HasEstimate || r.Permit == "Available in principle; approval required" {
				permit += r.Quantity
			}
		}
	}
	if restricted+unknown == 0 {
		return ""
	}
	return fmt.Sprintf("Seattle/UCAS equipment legality: %d restricted (%d permit-designated), %d unverified. See equipment review in character sheet; permits not assumed.", restricted, permit, unknown)
}
