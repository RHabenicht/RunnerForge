package srcapp

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

var legacyPowerLevel = regexp.MustCompile(`\s*\[(\d+)\]$`)
var legacyPhysicalMod = regexp.MustCompile(`(?i)^\s*\+(\d+)(BOD|ROD|QCK|RCK|STR|RTR)\s*$`)

// NSRCG 3.64 saves spell/power purchases in [Magic]. Read the typed fields
// as stored instead of inferring raised attributes from the final totals.
func importLegacyMagic(c *Character, fields map[string]string) {
	if fields == nil {
		return
	}
	if n := ParseLeadingInt(fields["BoughtSpellPts"]); n > 0 {
		c.SpellPointsPurchased = n
	}
	if value := fields["MageType"]; value != "" && value != "Not Selected" {
		c.Tradition = value
	}
	for _, key := range sortedKeys(fields, "Spell") {
		if _, err := strconv.Atoi(strings.TrimPrefix(key, "Spell")); err != nil {
			continue
		}
		v := strings.Split(fields[key], "~")
		p := Possession{Kind: "spells", Name: decUnderscore(v[0]), Raw: fields[key], Quantity: 1}
		if len(v) > 6 {
			if match := skillNum.FindStringSubmatch(v[6]); len(match) >= 2 {
				p.Rating, _ = strconv.Atoi(match[1])
			}
		}
		if len(v) > 7 {
			p.Source = v[7]
		}
		if item, ok := legacyCatalogueMatch(p); ok {
			p.CatalogID = item.ID
		}
		if p.Rating == 0 {
			c.LegacyWarnings = append(c.LegacyWarnings, "Spell Force requires review: "+p.Name)
		}
		c.Spells = append(c.Spells, p)
	}
	for _, key := range sortedKeys(fields, "Power") {
		if _, err := strconv.Atoi(strings.TrimPrefix(key, "Power")); err != nil {
			continue
		}
		v := strings.Split(fields[key], "~")
		p := Possession{Kind: "adept_powers", Name: strings.TrimSpace(decUnderscore(v[0])), Raw: fields[key], Quantity: 1, Rating: 1}
		if len(v) > 1 {
			if cost, err := strconv.ParseFloat(v[1], 64); err == nil && cost >= 0 && !math.IsInf(cost, 0) && !math.IsNaN(cost) {
				p.PointCost = &cost
			}
		}
		if len(v) > 2 {
			p.Modifiers = v[2]
		}
		if len(v) > 3 {
			p.Source = v[3]
		}
		lookup := p
		explicitLevel := false
		if match := legacyPowerLevel.FindStringSubmatch(strings.TrimSuffix(p.Name, "*")); len(match) == 2 {
			p.Rating, _ = strconv.Atoi(match[1])
			explicitLevel = true
			lookup.Name = strings.TrimSpace(strings.TrimSuffix(strings.TrimSuffix(p.Name, "*"), match[0])) + "*"
		}
		if name, above := improvedPhysicalAttribute(p); name != "" {
			unit := .5
			if above {
				unit = 1
			}
			// Explicit levels take precedence over a possibly stale total cost.
			// Some legacy records encode a total bonus, others just +1 per level.
			if !explicitLevel {
				if m := legacyPhysicalMod.FindStringSubmatch(p.Modifiers); len(m) > 0 {
					code := strings.ToUpper(m[2])
					expected := map[string]string{"Body": "BOD", "Quickness": "QCK", "Strength": "STR"}[name]
					if code == expected || code == "R"+expected[1:] {
						n, err := strconv.Atoi(m[1])
						if err == nil && n > 1 {
							p.Rating, explicitLevel = n, true
						}
					}
				}
			}
			if !explicitLevel {
				if p.PointCost != nil && *p.PointCost >= unit && *p.PointCost/unit <= 100 && *p.PointCost/unit == math.Trunc(*p.PointCost/unit) {
					p.Rating = int(*p.PointCost / unit)
				} else {
					c.LegacyWarnings = append(c.LegacyWarnings, "Improved Physical Attribute level requires review: "+p.Name)
				}
			}
			if explicitLevel && p.PointCost != nil && *p.PointCost != unit*float64(p.Rating) {
				c.LegacyWarnings = append(c.LegacyWarnings, "Improved Physical Attribute: saved cost differs from recorded level; recalculated: "+p.Name)
			}
			p.NormalizePhysicalAdeptPower()
		} else if item, ok := legacyCatalogueMatch(lookup); ok {
			p.CatalogID = item.ID
		} else {
			lookup.Name = strings.TrimSuffix(lookup.Name, "*") + "*"
			if item, ok := legacyCatalogueMatch(lookup); ok {
				p.CatalogID = item.ID
			}
		}
		if p.CatalogID == 0 {
			for i, prefix := range []string{"Imp Abl Artistic Skl/", "Imp Abl B/R Skl/", "Imp Abl Combat Skl/", "Imp Abl Phys Skl/", "Imp Abl Social Skl/", "Imp Abl Vehicle Skl/"} {
				if strings.HasPrefix(p.Name, prefix) {
					p.CatalogID = 4826 + i
					if p.PointCost != nil && *p.PointCost > 0 {
						p.Rating = int(math.Round(*p.PointCost / adeptLevelCost[p.CatalogID]))
					}
					break
				}
			}
		}
		if p.CatalogID == 0 && p.PointCost == nil {
			c.LegacyWarnings = append(c.LegacyWarnings, "Adept power cost requires review: "+p.Name)
		}
		if level := p.FixedAdeptRating(); level > 0 {
			p.Rating = level
		}
		c.AdeptPowers = append(c.AdeptPowers, p)
	}
	for _, key := range sortedKeys(fields, "MageGear") {
		if _, err := strconv.Atoi(strings.TrimPrefix(key, "MageGear")); err != nil {
			continue
		}
		v := strings.SplitN(fields[key], "~", 2)
		p := Possession{Kind: "magic_gear", Name: strings.TrimSpace(decUnderscore(v[0])), Raw: fields[key]}
		if len(v) == 2 {
			cols := strings.Split(v[1], "|")
			if len(cols) > 0 && cols[0] == "15" {
				p.UnitCost = legacyPrice(cols, 3)
			}
			p.Source = legacyBookPage(cols)
		}
		if item, ok := legacyCatalogueMatch(p); ok {
			p.CatalogID = item.ID
		}
		legacyStack(&p)
		if p.UnitCost == nil {
			c.LegacyWarnings = append(c.LegacyWarnings, fmt.Sprintf("Magic gear price requires review: %s", p.Name))
		}
		c.MagicGear = append(c.MagicGear, p)
	}
}
