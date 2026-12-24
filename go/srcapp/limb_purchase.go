package srcapp

import (
	"encoding/json"
	"fmt"
	"strings"
)

// A pair is two anatomical replacements, never a single capacity pool.
// Keep existing pair IDs in the catalog for compatibility; new purchases use
// the two corresponding individual records. Existing ambiguous saves are not
// silently assigned to anatomical positions.
func singleLimbID(id int) int {
	switch id {
	case 4382:
		return 4335
	case 4383:
		return 4336
	case 4386:
		return 4325
	case 4387:
		return 4326
	case 4390:
		return 4345
	}
	if pairedEnhancement(id) {
		return id - 1
	}
	return 0
}

func (ch *Character) availableLimbPositions(kind string) []string {
	available := []string{"left " + kind, "right " + kind}
	for _, p := range ch.Cyberware {
		if single := singleLimbID(p.CatalogID); pairedLimb(p.CatalogID) && (Possession{CatalogID: single}).LimbPositionKind() == kind {
			return nil
		}
		if p.LimbPositionKind() != kind {
			continue
		}
		if p.Count() != 1 || !p.ValidLimbPosition(p.LimbPosition) {
			return nil
		}
		for i, pos := range available {
			if pos == p.LimbPosition {
				available = append(available[:i], available[i+1:]...)
				break
			}
		}
	}
	return available
}

func (ch *Character) limbHostID(pos string) string {
	base := strings.ReplaceAll(pos, " ", "-")
	for n := 1; ; n++ {
		id := base
		if n > 1 {
			id = fmt.Sprintf("%s-%d", base, n)
		}
		used := false
		for _, p := range ch.Cyberware {
			if implantKey(p.InstallID) == id || implantKey(p.InstalledIn) == id {
				used = true
				break
			}
		}
		if !used {
			return id
		}
	}
}

func (ch *Character) appendCyberwarePurchase(p Possession) {
	single := singleLimbID(p.CatalogID)
	if single != 0 {
		item, ok := eligibilityItem(single)
		if ok && p.Count() == 1 && p.UnitCost != nil && *p.UnitCost%2 == 0 {
			// Split base price and Essence, retaining the total before any
			// location-based adjustments. Each row can be edited separately.
			p.CatalogID = single
			p.Name = item.Name
			price := *p.UnitCost / 2
			p.UnitCost = &price
			p.EssenceCost /= 2
			if raw, err := json.Marshal(item.Fields); err == nil {
				p.Raw = string(raw)
			}
			p.Source = strings.Join(item.Sources, ", ")
			p.Modifiers = fmt.Sprint(item.Fields["Mods"])
			p.Notes = fmt.Sprint(item.Fields["Notes"])
			if pairedEnhancement(single + 1) {
				if left, right, ok := ch.matchingLimbPair(p); ok {
					a, b := p, p
					a.InstalledIn, b.InstalledIn = left, right
					ch.Cyberware = append(ch.Cyberware, a, b)
					return
				}
			}
			ch.appendCyberwarePurchase(p)
			ch.appendCyberwarePurchase(p)
			return
		}
	}
	if _, ok := p.ImplantCapacity(); ok && p.Count() == 1 {
		if kind := p.LimbPositionKind(); kind != "" {
			if positions := ch.availableLimbPositions(kind); len(positions) > 0 {
				p.LimbPosition = positions[0]
				p.InstallID = ch.limbHostID(p.LimbPosition)
			}
		} else if p.torso() || p.skull() {
			pos := "torso"
			if p.skull() {
				pos = "head"
			}
			exists := false
			for _, cy := range ch.Cyberware {
				if (p.torso() && cy.torso()) || (p.skull() && cy.skull()) {
					exists = true
					break
				}
			}
			if !exists {
				p.InstallID = ch.limbHostID(pos)
			}
		}
	}
	ch.Cyberware = append(ch.Cyberware, p)
}

// Old saves sometimes contain an explicit catalog pair instead of two limbs.
// The pair unambiguously occupies both sides only when no other replacement
// of that kind exists. Preserve saved totals and original legacy text.
func (ch *Character) restoreUnambiguousLimbPairs() {
	for i := 0; i < len(ch.Cyberware); i++ {
		p := ch.Cyberware[i]
		if !pairedLimb(p.CatalogID) || p.Count() != 1 || p.InstallID != "" || p.InstalledIn != "" ||
			p.LimbPosition != "" || p.NetworkID != "" || p.NetworkHost != "" || p.NetworkTarget != "" ||
			p.UnitCost == nil || *p.UnitCost < 0 || *p.UnitCost%2 != 0 || p.EssenceUnresolved {
			continue
		}
		id := singleLimbID(p.CatalogID)
		kind := (Possession{CatalogID: id}).LimbPositionKind()
		if kind == "" {
			continue
		}
		conflict := false
		for j, other := range ch.Cyberware {
			if i == j {
				continue
			}
			if other.LimbPositionKind() == kind || (pairedLimb(other.CatalogID) && (Possession{CatalogID: singleLimbID(other.CatalogID)}).LimbPositionKind() == kind) {
				conflict = true
				break
			}
		}
		if conflict {
			continue
		}
		item, ok := eligibilityItem(id)
		if !ok {
			continue
		}
		p.CatalogID = id
		p.Name = item.Name
		p.Modifiers = fmt.Sprint(item.Fields["Mods"])
		price := *p.UnitCost / 2
		p.UnitCost = &price
		p.EssenceCost /= 2
		left, right := p, p
		left.LimbPosition, right.LimbPosition = "left "+kind, "right "+kind
		left.InstallID, right.InstallID = ch.limbHostID(left.LimbPosition), ch.limbHostID(right.LimbPosition)
		tail := append([]Possession(nil), ch.Cyberware[i+1:]...)
		ch.Cyberware = append(ch.Cyberware[:i], left, right)
		ch.Cyberware = append(ch.Cyberware, tail...)
		i++
	}
	for i := 0; i < len(ch.Cyberware); i++ {
		p := ch.Cyberware[i]
		if !pairedEnhancement(p.CatalogID) || p.Count() != 1 || p.InstallID != "" || p.InstalledIn != "" ||
			p.NetworkID != "" || p.NetworkHost != "" || p.NetworkTarget != "" || p.UnitCost == nil ||
			*p.UnitCost < 0 || *p.UnitCost%2 != 0 || p.EssenceUnresolved {
			continue
		}
		item, ok := eligibilityItem(singleLimbID(p.CatalogID))
		if !ok {
			continue
		}
		p.CatalogID = item.ID
		p.Name = item.Name
		p.Modifiers = fmt.Sprint(item.Fields["Mods"])
		left, right, ok := ch.matchingLimbPair(p)
		if !ok {
			continue
		}
		price := *p.UnitCost / 2
		p.UnitCost = &price
		p.EssenceCost /= 2
		a, b := p, p
		a.InstalledIn, b.InstalledIn = left, right
		tail := append([]Possession(nil), ch.Cyberware[i+1:]...)
		ch.Cyberware = append(ch.Cyberware[:i], a, b)
		ch.Cyberware = append(ch.Cyberware, tail...)
		i++
	}
}

// Only select an enhancement's destination when exactly one matching,
// individually identified pair is eligible. Otherwise the player selects.
func (ch *Character) matchingLimbPair(p Possession) (string, string, bool) {
	kind := p.enhancementKind()
	if kind == "" {
		return "", "", false
	}
	var candidates [][2]string
	for _, group := range []string{"arm", "leg"} {
		var ids [2]string
		eligible := true
		for j, side := range []string{"left ", "right "} {
			count := 0
			for _, h := range ch.Cyberware {
				if h.LimbPosition != side+group || !h.fullLimb() {
					continue
				}
				count++
				if _, ok := ch.uniqueHost(h.InstallID); ok && implantGrade(h.Grade) == implantGrade(p.Grade) {
					ids[j] = h.InstallID
				}
			}
			if count != 1 || ids[j] == "" {
				eligible = false
				break
			}
			for _, a := range ch.Cyberware {
				if a.enhancementKind() == kind && implantKey(a.InstalledIn) == implantKey(ids[j]) {
					eligible = false
					break
				}
			}
			if !eligible {
				break
			}
		}
		if eligible {
			candidates = append(candidates, ids)
		}
	}
	if len(candidates) != 1 {
		return "", "", false
	}
	return candidates[0][0], candidates[0][1], true
}
