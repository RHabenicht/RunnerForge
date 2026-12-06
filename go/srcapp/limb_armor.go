package srcapp

import (
	"fmt"
	"strings"
)

// Man & Machine pp. 35–37, 40, 45. Armor is undamaged installed plating only.
// Paired arm/leg zones use the mean of their two sides, including zero for
// uncovered sides. The book does not specify asymmetric-zone aggregation.
type LimbArmorRow struct {
	Host, Position                                 string
	Ballistic, Impact, Ablative                    int
	Concealability                                 float64
	Synthetic, ConcealmentProvisional, Provisional bool
}
type LimbArmorReport struct {
	Rows              []LimbArmorRow
	Ballistic, Impact int
	Provisional       bool
	Issues            []string
}

func (p Possession) BodyPlating() bool { return p.CatalogID >= 4391 && p.CatalogID <= 4415 }
func (p Possession) torso() bool       { return p.CatalogID == 4323 || p.CatalogID == 4333 }
func (p Possession) skull() bool       { return p.CatalogID == 4324 || p.CatalogID == 4334 }
func (p Possession) platingValues() (b, i, a int) {
	id := p.CatalogID
	switch {
	case id >= 4391 && id <= 4395:
		a = (id - 4390) * p.Count()
		b = 2 * a
		i = 2 * a
	case id >= 4396 && id <= 4405:
		b = (id - 4395) * p.Count()
	case id >= 4406 && id <= 4415:
		i = (id - 4405) * p.Count()
	}
	return
}
func (p Possession) concealModifier() (float64, bool) {
	id := p.CatalogID
	if p.BodyPlating() {
		b, i, a := p.platingValues()
		return -.5*float64(b+i-4*a) - float64(a), true
	}
	if p.enhancementKind() == "Strength" || p.enhancementKind() == "Quickness" {
		n := float64(p.enhancementRating())
		low, high := 1., 2.
		if p.enhancementKind() == "Quickness" {
			low, high = .5, 1
		}
		return -(min(n, 3)*low + max(n-3, 0)*high) * float64(p.Count()), true
	}
	if id >= 4515 && id <= 4524 {
		return -1 * float64(p.Count()), true
	}
	if id >= 4441 && id <= 4445 {
		return -3 * float64(p.Count()), true
	}
	m, ok := map[int]float64{4263: -1, 4321: 0, 4348: -1, 4417: -1, 4420: -1, 4421: -1, 4422: -2, 4423: -3, 4424: -2, 4425: -2, 4426: -2, 4427: -.5, 4433: -5, 4434: -.5, 4435: -3, 4436: -.5, 4446: -1, 4453: -.5, 4457: -.5, 4525: 0, 4526: 0, 4527: -4, 4528: -.5, 4529: -4, 4530: -.5, 4531: -.5, 4535: 0}[id]
	return m * float64(p.Count()), ok
}
func (ch *Character) LimbArmor() LimbArmorReport {
	var r LimbArmorReport
	slots := map[string]int{}
	for _, p := range ch.Cyberware {
		if p.LimbPositionKind() != "" && p.ValidLimbPosition(p.LimbPosition) {
			slots[p.LimbPosition]++
		}
		if p.torso() {
			slots["torso"] += p.Count()
		}
		if p.skull() {
			slots["head"] += p.Count()
		}
	}
	var bsum, isum float64
	for _, cap := range ch.ImplantCapacities() {
		h, ok := ch.uniqueHost(cap.ID)
		if !ok {
			continue
		}
		base, synthetic := map[int]float64{4323: 8, 4324: 10, 4325: 8, 4326: 8, 4327: 9, 4328: 9, 4329: 10, 4331: 10}[h.CatalogID]
		if synthetic {
			switch implantGrade(h.Grade) {
			case "alpha":
				base += 2
			case "beta":
				base += 4
			case "delta":
				base += 6
			}
		}
		pos := h.LimbPosition
		if h.skull() {
			pos = "head"
		}
		if h.torso() {
			pos = "torso"
		}
		row := LimbArmorRow{Host: cap.ID, Position: pos, Synthetic: synthetic, Concealability: base, Provisional: cap.Unresolved || cap.Used > cap.Capacity+1e-9}
		front, back := row, row
		front.Position = "front torso"
		back.Position = "back torso"
		hasArmor := false
		for _, p := range ch.Cyberware {
			if implantKey(p.InstalledIn) != implantKey(cap.ID) {
				continue
			}
			if synthetic {
				if m, known := p.concealModifier(); known {
					row.Concealability += m
				} else {
					row.ConcealmentProvisional = true
				}
			}
			if !p.BodyPlating() {
				continue
			}
			hasArmor = true
			dest := &row
			if h.torso() {
				switch strings.ToLower(strings.TrimSpace(p.ArmorFacing)) {
				case "front":
					dest = &front
				case "back":
					dest = &back
				default:
					row.Provisional = true
					r.Issues = append(r.Issues, "Torso plating requires front or back assignment: "+p.Name)
					continue
				}
			} else if p.ArmorFacing != "" {
				row.Provisional = true
				r.Issues = append(r.Issues, "Armor facing is only for cybertorso plating: "+p.Name)
			}
			if p.Count() < 1 {
				row.Provisional = true
				continue
			}
			b, i, a := p.platingValues()
			dest.Ballistic += b
			dest.Impact += i
			dest.Ablative += a
		}
		if row.ConcealmentProvisional {
			r.Issues = append(r.Issues, "Unverified concealability modifiers on host: "+cap.ID)
		}
		rows := []LimbArmorRow{row}
		if h.torso() {
			front.Concealability = row.Concealability
			back.Concealability = row.Concealability
			front.ConcealmentProvisional = row.ConcealmentProvisional
			back.ConcealmentProvisional = row.ConcealmentProvisional
			front.Provisional = row.Provisional
			back.Provisional = row.Provisional
			rows = []LimbArmorRow{front, back}
		}
		for _, v := range rows {
			if hasArmor && (pos == "" || slots[pos] != 1 || (!h.fullLimb() && !h.torso() && !h.skull())) {
				v.Provisional = true
				r.Issues = append(r.Issues, "Armor coverage requires anatomical or partial-limb review: "+cap.ID)
			}
			if v.Ballistic > 10 || v.Impact > 10 {
				v.Provisional = true
				r.Issues = append(r.Issues, "Body plating exceeds 10-point armor limit: "+v.Position)
			}
			if v.Provisional {
				if hasArmor {
					r.Provisional = true
				}
			} else {
				factor := 1.
				if h.LimbPositionKind() != "" {
					factor = .5
				}
				bsum += float64(v.Ballistic) * factor
				isum += float64(v.Impact) * factor
			}
			r.Rows = append(r.Rows, v)
		}
	}
	r.Ballistic = int(bsum / 5)
	r.Impact = int(isum / 5)
	return r
}
func (ch *Character) LimbArmorSummary() string {
	r := ch.LimbArmor()
	if len(r.Rows) == 0 {
		return ""
	}
	s := fmt.Sprintf("Cyberlimb plating (undamaged): average ballistic %d / impact %d; ballistic applies to armor Quickness penalty", r.Ballistic, r.Impact)
	if r.Provisional {
		s += " (provisional; invalid locations excluded)"
	}
	return s
}
