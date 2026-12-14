package surgery

import "testing"

func implantPlan() Plan {
	return Plan{Procedure: InstallCyberware, GMApproved: true, Medicine: 4, EquipmentRating: 4, HasConcealability: true, Negative: []string{"Essence Cost", "Obvious"}, Positive: []string{"Essence Reduction", "Concealed"}}
}

func TestAllOptions(t *testing.T) {
	pos, neg := 0, 0
	names := map[string]bool{}
	for _, o := range Options() {
		if names[o.Name] {
			t.Fatal("duplicate", o.Name)
		}
		names[o.Name] = true
		if o.Positive {
			pos++
			if o.Threshold < 1 || o.Threshold > 2 {
				t.Fatal(o)
			}
		} else {
			neg++
		}
	}
	if pos != 14 || neg != 12 {
		t.Fatalf("got %d positive %d negative", pos, neg)
	}
}
func TestGateAndLimits(t *testing.T) {
	cases := []struct {
		name   string
		change func(*Plan)
	}{
		{"unchecked GM gate", func(p *Plan) { p.GMApproved = false }},
		{"creation gate", func(p *Plan) { p.CharacterCreation = true }},
		{"negative count", func(p *Plan) { p.Negative = p.Negative[:1] }},
		{"Medicine cap", func(p *Plan) { p.Medicine = 1 }},
		{"equipment cap", func(p *Plan) { p.EquipmentRating = 1 }},
		{"wrong sign", func(p *Plan) { p.Positive = []string{"Obvious"} }},
		{"concealability", func(p *Plan) { p.HasConcealability = false }},
		{"wrong family", func(p *Plan) { p.Positive = []string{"Improved Healing"} }},
		{"duplicate Sensitive", func(p *Plan) { p.Negative = []string{"Sensitive", "Sensitive"} }},
		{"duplicate nanosurgery", func(p *Plan) { p.NanosurgeryCapable = true; p.Positive = []string{"Nanosurgery", "Nanosurgery"} }},
		{"unsupported NPC-only", func(p *Plan) { p.Procedure = "cybermancy" }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := implantPlan()
			c.change(&p)
			if p.Validate() == nil {
				t.Fatal("invalid plan accepted")
			}
		})
	}
	p := implantPlan()
	p.CharacterCreation = true
	p.GMApprovedCreationException = true
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}
	p.Negative = []string{"Essence Cost", "Essence Cost"}
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}
}
func TestProcedureOutcome(t *testing.T) {
	p := implantPlan()
	for _, c := range []struct {
		s, h                int
		ok                  bool
		neg, pos, extra, tn int
	}{
		{0, 3, false, 0, 0, 0, 4}, {1, 3, true, 2, 0, 0, 4}, {1, 4, true, 2, 0, 0, 4}, {2, 4, true, 1, 0, 0, 4}, {3, 4, true, 0, 0, 0, 4},
		{4, 5, true, 0, 0, 1, 4}, {4, 6, true, 0, 1, 0, 6}, {5, 6, true, 0, 1, 1, 6}, {5, 7, true, 0, 2, 0, 7}, {6, 9, true, 0, 2, 1, 7},
	} {
		o, e := p.ResolveList(c.s, c.h, 4)
		if e != nil || o.Succeeded != c.ok || len(o.Negative) != c.neg || len(o.Positive) != c.pos || o.UnusedSuccesses != c.extra || o.FinalThreshold != c.tn {
			t.Fatalf("%+v -> %+v %v", c, o, e)
		}
		if c.s == 2 && o.Negative[0] != "Obvious" {
			t.Fatal("wrong remaining negative")
		}
	}
}
func TestRepairMinimum(t *testing.T) {
	p := Plan{Procedure: CorrectBiowareStress, GMApproved: true, Medicine: 3, EquipmentRating: 3, Negative: []string{"Scar Tissue", "Bio Index Gain"}, Positive: []string{"Remove Stress Point"}}
	for _, s := range []int{0, 1, 2, 3, 4} {
		h := 8
		if s == 0 {
			h = 1
		}
		o, e := p.ResolveList(s, h, 4)
		if e != nil || o.Succeeded != (s >= 3) {
			t.Fatalf("%d %+v %v", s, o, e)
		}
	}
}
func TestProcedureSpecific(t *testing.T) {
	p := Plan{Procedure: CosmeticSerious, GMApproved: true, Medicine: 2, EquipmentRating: 2, HumanLookingEligible: true, Negative: []string{"Scarring", "Essence Loss"}, Positive: []string{"Human Looking", "Natural Look"}}
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}
	p.Procedure = CosmeticModerate
	if p.Validate() == nil {
		t.Fatal("Human Looking on moderate procedure")
	}
	p.Procedure = CosmeticSerious
	p.HumanLookingEligible = false
	if p.Validate() == nil {
		t.Fatal("ineligible Human Looking")
	}
	p = implantPlan()
	p.Procedure = RemoveCyberware
	if p.Validate() == nil {
		t.Fatal("Essence Reduction on removal")
	}
	p = Plan{Procedure: TreatDeadlyWound, GMApproved: true, Medicine: 3, EquipmentRating: 3, Negative: []string{"Wound Effect", "Mangled Part"}}
	if p.Validate() == nil {
		t.Fatal("Mangled Part on deadly-wound procedure")
	}
	p.Procedure = TreatPermanentDamage
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}
}
func TestBaseTargets(t *testing.T) {
	for p, want := range map[Procedure]int{CosmeticMinor: 3, CosmeticModerate: 5, CosmeticSerious: 6, InstallCyberware: 4, RemoveCyberware: 3, UpgradeCyberware: 4, RepairCyberwareStress: 3, RepairCyberwareFailure: 4, CorrectBiowareStress: 4, CorrectBiowareFailure: 5, CorrectAttributeStress: 5, CorrectAttributeFailure: 6, InstallBioware: 5, RemoveBioware: 4, Transplant: 5} {
		got, ok := BaseTarget(p)
		if !ok || got != want {
			t.Fatalf("%s %d %t", p, got, ok)
		}
	}
	if _, ok := BaseTarget(TreatDeadlyWound); ok {
		t.Fatal("trauma incorrectly has fixed target")
	}
}
