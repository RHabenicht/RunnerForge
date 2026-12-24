package srcapp

import (
	"fmt"
	"strings"
)

// SR3 pp.44, 101, 138, 174, 301–303; M&M pp.32–33, 45, 67, 69,
// 72, 74; Matrix pp.17–20, 26, 42. These are undamaged mode profiles,
// not a combat-turn simulator or a cyberdeck construction system.
type MatrixSetup struct {
	MPCP             int    `json:"mpcp"`
	ResponseIncrease int    `json:"response_increase"`
	Interface        string `json:"interface"`  // hot or cold
	Connection       string `json:"connection"` // pure dni, manual, trodes
	RealityFilter    bool   `json:"reality_filter,omitempty"`
}
type InitiativeProfile struct {
	Name                                 string
	Reaction, InitiativeBase, Dice, Pool int
	PoolName                             string
}

func (ch *Character) wiredHardware() (level int, stepped, triggered bool, count int) {
	var system Possession
	for _, p := range ch.Cyberware {
		if p.Count() < 1 {
			continue
		}
		switch p.CatalogID {
		case 4075:
			level = 1
		case 4077, 4079:
			level = 2
		case 4080, 4082:
			level = 3
		default:
			continue
		}
		system = p
		count += p.Count()
	}
	if count != 1 {
		return
	}
	stepped = system.CatalogID == 4079 || system.CatalogID == 4082
	expected := map[int]int{1: 4076, 2: 4078, 3: 4081}[level]
	triggers := 0
	for _, p := range ch.Cyberware {
		if p.CatalogID == expected && p.Count() > 0 && normalizedGrade(p.Grade) == normalizedGrade(system.Grade) {
			triggers += p.Count()
		}
	}
	triggered = stepped || triggers == 1
	return
}
func normalizedGrade(s string) string {
	s = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(s)), "used ")
	if s == "" || s == "standard" {
		return "basic"
	}
	return s
}
func (ch *Character) wiredLevel() (int, error) {
	level, stepped, triggered, count := ch.wiredHardware()
	if ch.WiredActiveLevel == nil {
		return level, nil
	}
	active := *ch.WiredActiveLevel
	if count != 1 || active < 0 || active > level {
		return level, fmt.Errorf("Wired activation requires one installed system and a level from 0 to %d", level)
	}
	if active == level {
		return level, nil
	}
	if !triggered {
		return level, fmt.Errorf("Changing wired activation requires a compatible reflex trigger")
	}
	if active != 0 && !stepped {
		return level, fmt.Errorf("Intermediate wired levels require a stepped reflex trigger")
	}
	return active, nil
}
func (m MatrixSetup) Validate() error {
	if m.MPCP < 1 || m.MPCP > 100 {
		return fmt.Errorf("Matrix MPCP must be a positive rating (application entry limit 100)")
	}
	if m.ResponseIncrease < 0 || m.ResponseIncrease > min(3, m.MPCP/4) {
		return fmt.Errorf("Response Increase exceeds min(3, MPCP/4)")
	}
	if m.Interface != "hot" && m.Interface != "cold" {
		return fmt.Errorf("ASIST must be hot or cold")
	}
	if m.Connection != "pure dni" && m.Connection != "manual" && m.Connection != "trodes" {
		return fmt.Errorf("Connection must be pure DNI, manual, or trodes")
	}
	return nil
}
func (ch *Character) ConfigureInitiative(level *int, m *MatrixSetup) error {
	if d := ch.DeckLoadout; d != nil && (m == nil || m.MPCP != d.MPCP || m.ResponseIncrease != d.ResponseIncrease) {
		return fmt.Errorf("Change or clear the cyberdeck loadout before changing its MPCP or Response Increase")
	}
	if d := ch.DeckLoadout; d != nil && d.Construction != nil && m != nil {
		if (d.Construction.ASIST == "cold" && m.Interface == "hot") || (!d.Construction.RealityFilter && m.RealityFilter) {
			return fmt.Errorf("Matrix profile uses hardware absent from custom construction")
		}
	}
	copy := *ch
	copy.WiredActiveLevel = level
	copy.MatrixSetup = m
	if _, err := copy.wiredLevel(); err != nil {
		return err
	}
	if m != nil {
		if err := m.Validate(); err != nil {
			return err
		}
	}
	ch.WiredActiveLevel = nil
	if level != nil {
		v := *level
		ch.WiredActiveLevel = &v
	}
	ch.MatrixSetup = nil
	if m != nil {
		v := *m
		ch.MatrixSetup = &v
	}
	return nil
}
func (ch *Character) ModeIssues() []string {
	var issues []string
	_, _, _, n := ch.wiredHardware()
	if n != 1 && ch.WiredActiveLevel != nil {
		issues = append(issues, "Wired activation recorded without one installed wired system")
	}
	vcr, _, blocked := ch.rigHardware()
	if vcr > 1 {
		issues = append(issues, "Duplicate vehicle control rigs require review")
	}
	if vcr > 0 && blocked {
		issues = append(issues, "Rigged profile unavailable with incompatible reflex system")
	}
	if m := ch.MatrixSetup; m != nil {
		if err := m.Validate(); err != nil {
			issues = append(issues, err.Error())
		}
		if m.Connection != "trodes" {
			found := false
			for _, p := range ch.Cyberware {
				switch p.CatalogID {
				case 4188, 4263, 4268, 4548:
					found = found || p.Count() > 0
				}
			}
			if !found {
				issues = append(issues, "Matrix datajack connection requires a compatible datajack; verify imported/custom hardware")
			}
		}
		for _, ids := range [][2]int{{4271, 4272}, {4280, 4282}} {
			count := 0
			for _, p := range ch.Cyberware {
				if p.CatalogID >= ids[0] && p.CatalogID <= ids[1] && p.Count() > 0 {
					count += p.Count()
				}
			}
			if count > 1 {
				issues = append(issues, "Duplicate Matrix pool implant ratings require review; affected bonus withheld")
			}
		}
	}
	return issues
}
func (ch *Character) rigHardware() (count, level int, blocked bool) {
	for _, p := range ch.Cyberware {
		if p.Count() < 1 {
			continue
		}
		switch {
		case p.CatalogID >= 4619 && p.CatalogID <= 4621:
			count += p.Count()
			level = p.CatalogID - 4618
		case p.CatalogID >= 3925 && p.CatalogID <= 3927, p.CatalogID >= 3986 && p.CatalogID <= 3989:
			blocked = true
		}
	}
	return
}
func (ch *Character) RiggedProfile() (InitiativeProfile, bool) {
	count, level, blocked := ch.rigHardware()
	if count != 1 || blocked || ch.Shapeshifter != nil {
		return InitiativeProfile{}, false
	}
	// No physical Reaction/Initiative augmentation carries over; cerebral
	// Intelligence affects dice pools. M&M explicitly excludes toner and thyroid
	// Quickness from Control Pool; use purchased Quickness for this profile.
	base := (ch.EffectiveAttribute("Quickness") + ch.AdeptPhysicalAttributeBonus("Quickness") + ch.BiologicalNaturalAttribute("Intelligence")) / 2
	reaction := base + 2*level
	return InitiativeProfile{"Rigged", reaction, reaction, 1 + level, reaction, "Control"}, true
}
func (ch *Character) AstralProfile() (InitiativeProfile, bool) {
	if ch.MagicChoice() != "Full Magician" || !ch.Awakened() || ch.Magic() < 1 || ch.Shapeshifter != nil {
		return InitiativeProfile{}, false
	}
	i := ch.BiologicalNaturalAttribute("Intelligence")
	pool := (i + ch.EffectiveAttribute("Willpower") + ch.EffectiveAttribute("Charisma")) / 2
	return InitiativeProfile{"Astral projection", i, i + 20, 1, pool, "Astral Combat"}, true
}
func (ch *Character) MatrixProfile() (InitiativeProfile, bool) {
	m := ch.MatrixSetup
	if m == nil || m.Validate() != nil || ch.Shapeshifter != nil {
		return InitiativeProfile{}, false
	}
	if d := ch.DeckLoadout; d != nil && (d.Validate() != nil || d.MPCP != m.MPCP || d.ResponseIncrease != m.ResponseIncrease) {
		return InitiativeProfile{}, false
	}
	i := ch.BiologicalNaturalAttribute("Intelligence")
	r := InitiativeProfile{Name: "Matrix (" + m.Interface + ", " + m.Connection + ")", Reaction: (ch.EffectiveAttribute("Quickness") + ch.AdeptPhysicalAttributeBonus("Quickness") + i) / 2, Dice: 1, PoolName: "Hacking"}
	if m.Connection == "pure dni" {
		r.Reaction = i
	}
	if m.Interface == "hot" {
		r.Reaction += 2 * m.ResponseIncrease
		r.Dice += m.ResponseIncrease
		if m.Connection == "pure dni" {
			r.Reaction += 2
			r.Dice++
		}
		r.Pool = (i + m.MPCP) / 3
		for _, ids := range [][2]int{{4271, 4272}, {4280, 4282}} {
			count, level := 0, 0
			for _, p := range ch.Cyberware {
				if p.CatalogID >= ids[0] && p.CatalogID <= ids[1] && p.Count() > 0 {
					count += p.Count()
					level = p.CatalogID - ids[0] + 1
				}
			}
			if count == 1 {
				r.Pool += level
			}
		}
	}
	if m.RealityFilter {
		r.Reaction += 2
		r.Dice++
	}
	if m.Connection == "trodes" {
		r.Reaction = max(1, r.Reaction/2)
		r.Dice = min(2, r.Dice)
	}
	r.InitiativeBase = r.Reaction
	return r, true
}
func (ch *Character) InitiativeModesSummary() string {
	var lines []string
	if level, err := ch.wiredLevel(); err == nil {
		if n, _, _, count := ch.wiredHardware(); count == 1 {
			lines = append(lines, fmt.Sprintf("Wired reflexes: active %d / installed %d", level, n))
		}
	}
	for _, get := range []func() (InitiativeProfile, bool){ch.RiggedProfile, ch.MatrixProfile, ch.AstralProfile} {
		if r, ok := get(); ok {
			lines = append(lines, fmt.Sprintf("%s: Reaction %d; Initiative %d + %dD6; %s Pool %d", r.Name, r.Reaction, r.InitiativeBase, r.Dice, r.PoolName, r.Pool))
		}
	}
	return strings.Join(lines, "; ")
}
