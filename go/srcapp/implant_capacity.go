package srcapp

import (
	"fmt"
	"math"
	"strings"
)

// Man & Machine pp. 35–37, 40, 45. These are published capacity
// values, keyed to individually identified catalog records, not name matches.
var limbCapacity = map[int]float64{
	4323: 3, 4324: 1, 4325: 5, 4326: 10, 4327: 2, 4328: 4, 4329: 1, 4331: 1,
	4333: 7, 4334: 2, 4335: 10, 4336: 20, 4337: 4, 4338: 8, 4339: 2, 4341: 2, 4345: 10,
}

// A paired purchase is deliberately not a single shared capacity pool.
func pairedLimb(id int) bool {
	return id == 4382 || id == 4383 || id == 4386 || id == 4387 || id == 4390
}

// ImplantCapacity calculates per-limb capacity after grade reduction. No
// capacity is inferred for an unknown or paired replacement.
func (p Possession) ImplantCapacity() (float64, bool) {
	base, ok := limbCapacity[p.CatalogID]
	if !ok {
		return 0, false
	}
	if _, _, valid := p.CyberGrade(); !valid {
		return 0, false
	}
	factor := 1.0
	switch implantGrade(p.Grade) {
	case "alpha":
		factor = .9
	case "beta":
		factor = .8
	case "delta":
		factor = .75
	}
	return math.Round(base*factor*4) / 4, true
}
func implantGrade(s string) string {
	s = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(s)), "used ")
	if s == "" || s == "standard" {
		return "basic"
	}
	return s
}

// Verified accessory subset, M&M pp.36,37,40. A fixed ECU value is
// per purchased entry (some catalog records represent multiple points).
func (p Possession) PublishedECU() (float64, bool) {
	id := p.CatalogID
	switch {
	case id == 100542:
		return .5, true
	case id == 4330 || id == 4332 || id == 4340 || id == 4342:
		return 1, true // quick-release replacement modification
	case id >= 4349 && id <= 4359 && id%2 == 1:
		return math.Max(0, float64((id-4349)/2+1-3)), true // single Quickness
	case id >= 4361 && id <= 4371 && id%2 == 1:
		return math.Max(0, float64((id-4361)/2+1-3)), true // single Strength
	case id >= 4373 && id <= 4375:
		return float64(id - 4372), true // Quickness with torso
	case id >= 4376 && id <= 4378:
		return float64(id - 4375), true // Strength with torso
	case id >= 4391 && id <= 4395:
		return float64(id - 4390), true // ablative
	case id >= 4396 && id <= 4405:
		return float64(id-4395) * .5, true // ballistic
	case id >= 4406 && id <= 4415:
		return float64(id-4405) * .5, true // impact
	case id >= 4441 && id <= 4445:
		return 4 + float64(id-4440)*.5, true // jacks
	case id >= 4479 && id <= 4486:
		return 5, true
	case id >= 4487 && id <= 4494:
		return .25, true
	case id >= 4495 && id <= 4504:
		return .5, true
	case id >= 4505 && id <= 4514:
		return .25, true
	case id >= 4469 && id <= 4478:
		return .25, true
	}
	values := map[int]float64{4263: .5, 4321: .25, 4348: 1, 4416: 4, 4417: 4, 4419: 1, 4420: 1, 4421: 1.5, 4422: 2, 4423: 3, 4424: 2.5, 4425: 3.5, 4426: 2, 4427: .25, 4428: 2, 4429: 4, 4430: .25, 4431: .25, 4432: 4, 4433: .5, 4434: 1, 4435: .25, 4436: .5, 4438: 1, 4439: .5, 4440: 1, 4446: 3, 4447: 3, 4448: 5, 4449: 5, 4450: 7, 4451: 7, 4452: 7, 4453: 1, 4457: 1, 4525: .5, 4526: .5, 4527: .5, 4528: 1, 4529: 4, 4530: .5, 4531: .5, 4534: 3, 4535: .25, 4515: 4, 4516: 4, 4517: 4, 4518: 4, 4519: 4, 4520: 4, 4521: 4, 4522: 4, 4523: 4, 4524: 4}
	v, ok := values[id]
	return v, ok
}
func (p Possession) ECUCost() (float64, bool) {
	if v, ok := p.PublishedECU(); ok {
		return v, true
	}
	if p.CustomECU != nil && !math.IsNaN(*p.CustomECU) && !math.IsInf(*p.CustomECU, 0) && *p.CustomECU >= 0 && *p.CustomECU <= 100 {
		return *p.CustomECU, true
	}
	return 0, false
}
func pairedEnhancement(id int) bool {
	return (id >= 4350 && id <= 4360 && id%2 == 0) || (id >= 4362 && id <= 4372 && id%2 == 0)
}
func limbEnhancement(id int) bool {
	return id == 100542 || (id >= 4447 && id <= 4452) || limbStructuralEnhancement(id)
}
func limbStructuralEnhancement(id int) bool {
	return id == 4330 || id == 4332 || id == 4340 || id == 4342 || id == 4348 || (id >= 4349 && id <= 4378) || (id >= 4391 && id <= 4415) || id == 4417
}
func implantKey(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

type ImplantCapacityRow struct {
	ID, Name       string
	Capacity, Used float64
	Integrity      int
	Unresolved     bool
}

func (ch *Character) ImplantCapacityReport() ([]ImplantCapacityRow, []string) {
	var rows []ImplantCapacityRow
	var issues []string
	hosts := map[string]int{}
	enhancements := map[string]map[string]bool{}
	for _, p := range ch.Cyberware {
		key := implantKey(p.InstallID)
		if pairedLimb(p.CatalogID) {
			issues = append(issues, "Separate paired cyberlimbs into individual purchases before assigning capacity: "+p.Name)
		}
		if key == "" {
			continue
		}
		if p.SensoryHost() {
			continue
		}
		cap, ok := p.ImplantCapacity()
		if !ok || p.Count() != 1 || implantKey(p.InstalledIn) != "" {
			issues = append(issues, "Capacity host must be a single supported cyberlimb: "+p.Name)
			continue
		}
		if _, exists := hosts[key]; exists {
			issues = append(issues, "Duplicate implant host ID: "+p.InstallID)
			if hosts[key] >= 0 {
				rows[hosts[key]].Unresolved = true
			}
			hosts[key] = -1
			continue
		}
		hosts[key] = len(rows)
		rows = append(rows, ImplantCapacityRow{ID: p.InstallID, Name: p.Name, Capacity: cap})
	}
	for _, p := range ch.Cyberware {
		key := implantKey(p.InstalledIn)
		if key == "" {
			if limbEnhancement(p.CatalogID) {
				issues = append(issues, "Limb enhancement needs a host assignment: "+p.Name)
			}
			continue
		}
		if _, ok := ch.sensoryHostFor(p); ok {
			continue
		}
		i, ok := hosts[key]
		if _, unique := ch.uniqueHost(p.InstalledIn); !ok || i < 0 || !unique {
			issues = append(issues, "Missing or ambiguous implant host for "+p.Name+": "+p.InstalledIn)
			continue
		}
		row := &rows[i]
		if kind := p.enhancementKind(); kind != "" {
			if enhancements[key] == nil {
				enhancements[key] = map[string]bool{}
			}
			if enhancements[key][kind] || (kind != "Integrity" && p.Count() != 1) {
				row.Unresolved = true
				issues = append(issues, "Use one total enhancement rating per limb and type: "+p.Name)
			}
			enhancements[key][kind] = true
			if kind == "Integrity" && (p.Count() < 1 || p.Count() > 3) {
				row.Unresolved = true
				issues = append(issues, "Cyberlimb Integrity enhancement is limited to 3 points: "+p.Name)
			}
			if kind == "Integrity" && p.Count() >= 1 && p.Count() <= 3 {
				row.Integrity += p.Count()
			}
			h, _ := ch.uniqueHost(p.InstalledIn)
			if kind != "Integrity" && !h.fullLimb() && !p.validPartialStrength(h) {
				row.Unresolved = true
				issues = append(issues, "Enhancement requires a full limb or supported partial Strength rating 1–3: "+p.Name)
			}
		}
		if p.torsoAssistedEntry() && !ch.hasUniqueCybertorso() {
			row.Unresolved = true
			issues = append(issues, "Torso-assisted enhancement requires one cybertorso: "+p.Name)
		}
		h, _ := ch.uniqueHost(p.InstalledIn)
		if problem := p.anatomicalHostIssue(h); problem != "" {
			row.Unresolved = true
			issues = append(issues, problem)
		}
		if _, known := p.LimbInstalledEssence(); !known {
			issues = append(issues, "Installed Essence requires review: "+p.Name)
		}
		if _, isHost := p.ImplantCapacity(); isHost || p.SensoryHost() || pairedLimb(p.CatalogID) || implantKey(p.InstallID) != "" {
			row.Unresolved = true
			issues = append(issues, "A replacement limb cannot be installed as an accessory: "+p.Name)
			continue
		}
		if pairedEnhancement(p.CatalogID) {
			row.Unresolved = true
			issues = append(issues, "Separate paired limb enhancements into individual purchases: "+p.Name)
			continue
		}
		ecu, known := p.ECUCost()
		if !known || p.Count() < 1 {
			row.Unresolved = true
			issues = append(issues, "Equipment capacity requires review: "+p.Name)
			continue
		}
		row.Used += ecu * float64(p.Count())
		if limbStructuralEnhancement(p.CatalogID) {
			for _, host := range ch.Cyberware {
				if implantKey(host.InstallID) == key && implantGrade(host.Grade) != implantGrade(p.Grade) {
					row.Unresolved = true
					issues = append(issues, "Limb enhancement grade must match host: "+p.Name)
					break
				}
			}
		}
	}
	for i, row := range rows {
		if row.Unresolved || row.Used > row.Capacity+1e-9 {
			rows[i].Integrity = 0
		}
		if row.Used > row.Capacity+1e-9 {
			issues = append(issues, fmt.Sprintf("Implant %s exceeds capacity: %.2f / %.2f ECU", row.ID, row.Used, row.Capacity))
		}
	}
	return rows, issues
}
func (ch *Character) ImplantCapacities() []ImplantCapacityRow {
	rows, _ := ch.ImplantCapacityReport()
	return rows
}

// Published installed Essence charges from Man & Machine pp. 36–37, 39–40.
// Unverified compound entries deliberately retain their stored standalone cost.
func (p Possession) LimbInstalledEssence() (float64, bool) {
	id := p.CatalogID
	switch {
	case id == 100542:
		return 0, true
	case id == 4330 || id == 4332 || id == 4340 || id == 4342:
		return 0, true
	case id >= 4349 && id <= 4359 && id%2 == 1:
		return .3 * math.Max(0, float64((id-4349)/2+1-3)), true
	case id >= 4361 && id <= 4371 && id%2 == 1:
		return .4 * math.Max(0, float64((id-4361)/2+1-3)), true
	case id >= 4373 && id <= 4375:
		return .3 * float64(id-4372), true
	case id >= 4376 && id <= 4378:
		return .4 * float64(id-4375), true
	case id >= 4391 && id <= 4415:
		return 0, true
	case id >= 4441 && id <= 4445:
		return .25, true
	}
	v, ok := map[int]float64{4263: .2, 4321: 0, 4348: 0, 4416: .1, 4417: 0, 4419: 0, 4420: 0, 4421: 0, 4422: 0, 4423: 0, 4424: 0, 4425: 0, 4426: 0, 4427: 0, 4428: 0, 4429: 0, 4430: .1, 4431: 0, 4432: 0, 4433: 0, 4434: 0, 4435: 0, 4436: 0, 4438: 0, 4439: 0, 4440: .1, 4446: 0, 4447: 0, 4448: 0, 4449: 0, 4450: 0, 4451: 0, 4452: 1, 4453: 0, 4457: 0, 4525: .25, 4526: .25, 4527: 0, 4528: 0, 4529: .5, 4530: .1, 4531: .1, 4534: 0, 4535: 0, 4515: 0, 4516: 0, 4517: 0, 4518: 0, 4519: 0, 4520: 0, 4521: 0, 4522: 0, 4523: 0, 4524: 0}[id]
	return v, ok
}
func (ch *Character) limbAccessoryCharge(p Possession) (float64, bool) {
	host, ok := ch.uniqueHost(p.InstalledIn)
	if !ok {
		return 0, false
	}
	if _, ok := host.ImplantCapacity(); !ok {
		return 0, false
	}
	if _, _, ok := p.CyberGrade(); !ok || p.Count() < 1 || p.InstallID != "" || pairedEnhancement(p.CatalogID) || (limbStructuralEnhancement(p.CatalogID) && implantGrade(p.Grade) != implantGrade(host.Grade)) {
		return 0, false
	}
	for _, r := range ch.ImplantCapacities() {
		if implantKey(r.ID) == implantKey(host.InstallID) && (r.Unresolved || r.Used > r.Capacity+1e-9) {
			return 0, false
		}
	}
	base, known := p.LimbInstalledEssence()
	if !known {
		return 0, false
	}
	if p.enhancementRating() > 3 && ch.hasUniqueCybertorso() {
		base = math.Ceil(base*50-1e-9) / 100
	}
	return gradedEssence(p, base), true
}

// M&M p.35: price of each additional enhancement type beyond the first is +10%.
// Purchase order is the character's saved cyberware list order; never reorder it
// when exporting. Invalid or unsupported installations retain base prices.
func (p Possession) fullLimb() bool {
	switch p.CatalogID {
	case 4325, 4326, 4335, 4336, 4345:
		return true
	}
	return false
}
func (p Possession) enhancementKind() string {
	id := p.CatalogID
	switch {
	case id == 4348:
		return "Integrity"
	case (id >= 4349 && id <= 4359 && id%2 == 1) || (id >= 4373 && id <= 4375):
		return "Quickness"
	case (id >= 4361 && id <= 4371 && id%2 == 1) || (id >= 4376 && id <= 4378):
		return "Strength"
	}
	return ""
}
func (ch *Character) limbEnhancementPriceFactor(p Possession) float64 {
	kind := p.enhancementKind()
	if kind == "" {
		return 1
	}
	if _, ok := ch.limbAccessoryCharge(p); !ok {
		return 1
	}
	for _, other := range ch.Cyberware {
		k := other.enhancementKind()
		if k == "" || implantKey(other.InstalledIn) != implantKey(p.InstalledIn) {
			continue
		}
		if k != kind {
			return 1.1
		}
		return 1
	}
	return 1
}
