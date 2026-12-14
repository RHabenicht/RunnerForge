// Package surgery contains the isolated SR3 procedural-list rules from
// Man & Machine, printed pp. 144–150. It never modifies a character.
package surgery

import (
	"fmt"
)

type Procedure string

const (
	CosmeticMinor           Procedure = "cosmetic-minor"
	CosmeticModerate        Procedure = "cosmetic-moderate"
	CosmeticSerious         Procedure = "cosmetic-serious"
	InstallCyberware        Procedure = "install-cyberware"
	RemoveCyberware         Procedure = "remove-cyberware"
	RepairCyberwareStress   Procedure = "repair-cyberware-stress"
	RepairCyberwareFailure  Procedure = "repair-cyberware-failure"
	UpgradeCyberware        Procedure = "upgrade-cyberware"
	CorrectBiowareStress    Procedure = "correct-bioware-stress"
	CorrectBiowareFailure   Procedure = "correct-bioware-failure"
	CorrectAttributeStress  Procedure = "correct-attribute-stress"
	CorrectAttributeFailure Procedure = "correct-attribute-failure"
	InstallBioware          Procedure = "install-bioware"
	RemoveBioware           Procedure = "remove-bioware"
	Transplant              Procedure = "transplant-organ-limb"
	TreatDeadlyWound        Procedure = "treat-deadly-wound"
	TreatPermanentDamage    Procedure = "treat-permanent-damage"
)

type Option struct {
	Name      string
	Positive  bool
	Threshold int // optional character-generation BP cost equals this for positive options
	Page      int
}

var optionList = []Option{
	{"Bio Index Gain", false, 0, 149}, {"Essence Cost", false, 0, 149},
	{"Essence Loss", false, 0, 149}, {"Fragility", false, 0, 149},
	{"Mangled Part", false, 0, 149}, {"Marred Appearance", false, 0, 149},
	{"Obvious", false, 0, 149}, {"Scarring", false, 0, 149},
	{"Scar Tissue", false, 0, 149}, {"Sensitive", false, 0, 149},
	{"Surgical Stress", false, 0, 150}, {"Wound Effect", false, 0, 150},
	{"Bio Index Reduction", true, 1, 150}, {"Bio Index Slot", true, 2, 150},
	{"Concealed", true, 1, 150}, {"Essence Reduction", true, 2, 150},
	{"Essence Slot", true, 2, 150}, {"Human Looking", true, 2, 150},
	{"Improved Healing", true, 1, 150}, {"Improved Looks", true, 2, 150},
	{"Nanosurgery", true, 2, 150}, {"Natural Look", true, 1, 150},
	{"Remove Stress Point", true, 1, 150}, {"Redundancy", true, 2, 150},
	{"Rugged", true, 1, 150}, {"Trauma Control", true, 2, 150},
}

func Options() []Option { return append([]Option(nil), optionList...) }

func lookup(name string) (Option, bool) {
	for _, o := range optionList {
		if o.Name == name {
			return o, true
		}
	}
	return Option{}, false
}

func family(p Procedure) string {
	switch p {
	case CosmeticMinor, CosmeticModerate, CosmeticSerious:
		return "cosmetic"
	case InstallCyberware, RemoveCyberware, RepairCyberwareStress, RepairCyberwareFailure, UpgradeCyberware:
		return "implant"
	case CorrectBiowareStress, CorrectBiowareFailure, CorrectAttributeStress, CorrectAttributeFailure:
		return "therapeutic"
	case InstallBioware, RemoveBioware, Transplant:
		return "transimplant"
	case TreatDeadlyWound, TreatPermanentDamage:
		return "trauma"
	}
	return ""
}

// BaseTarget returns the printed unmodified procedure TN (pp. 147–148).
// Trauma requires wound modifiers supplied by the caller, and is not given a fixed TN.
func BaseTarget(p Procedure) (int, bool) {
	switch p {
	case CosmeticMinor, RemoveCyberware, RepairCyberwareStress:
		return 3, true
	case InstallCyberware, UpgradeCyberware, RepairCyberwareFailure, CorrectBiowareStress, RemoveBioware:
		return 4, true
	case CosmeticModerate, CorrectBiowareFailure, CorrectAttributeStress, InstallBioware, Transplant:
		return 5, true
	case CosmeticSerious, CorrectAttributeFailure:
		return 6, true
	}
	return 0, false
}

// Plan is a transient planning input. Approval must be explicit, with Go's
// default false. Persistent approvals and historical option limits belong in
// the future character/implant integration, not this package.
type Plan struct {
	Procedure                   Procedure
	GMApproved                  bool
	CharacterCreation           bool
	GMApprovedCreationException bool
	Medicine                    int
	EquipmentRating             int
	NanosurgeryCapable          bool
	HasConcealability           bool
	HumanLookingEligible        bool     // caller verifies dwarf, elf or ork
	Negative                    []string // ordered: at 2 successes, only the second applies
	Positive                    []string // ordered, cumulative threshold
}

func permitted(p Plan, name string) bool {
	f := family(p.Procedure)
	switch name {
	case "Bio Index Gain", "Surgical Stress":
		return f == "therapeutic" || f == "transimplant"
	case "Essence Cost", "Redundancy":
		return f == "implant"
	case "Essence Loss", "Marred Appearance":
		return f == "cosmetic" || f == "trauma"
	case "Fragility", "Sensitive":
		return f == "implant" || p.Procedure == InstallBioware || p.Procedure == RemoveBioware
	case "Mangled Part":
		return p.Procedure == TreatPermanentDamage
	case "Obvious", "Concealed":
		return f == "implant" && p.HasConcealability
	case "Scarring", "Natural Look", "Improved Looks":
		return f == "cosmetic"
	case "Scar Tissue":
		return f == "therapeutic"
	case "Wound Effect", "Improved Healing", "Trauma Control":
		return f == "trauma"
	case "Bio Index Reduction":
		return p.Procedure == InstallBioware || p.Procedure == RemoveBioware
	case "Bio Index Slot":
		return p.Procedure == InstallBioware
	case "Essence Reduction":
		return p.Procedure == InstallCyberware || p.Procedure == UpgradeCyberware
	case "Essence Slot":
		return p.Procedure == InstallCyberware
	case "Human Looking":
		return p.Procedure == CosmeticSerious && p.HumanLookingEligible
	case "Nanosurgery":
		return f != "" && p.NanosurgeryCapable
	case "Remove Stress Point":
		return f == "implant" || f == "therapeutic"
	case "Rugged":
		return f == "implant" || f == "therapeutic" || f == "transimplant"
	}
	return false
}

// Validate checks only the procedural list. It does not roll dice, buy surgery,
// apply implants, or authorize repeating an option on an already-treated item.
func (p Plan) Validate() error {
	if family(p.Procedure) == "" {
		return fmt.Errorf("unknown or NPC-only procedure: %s", p.Procedure)
	}
	if !p.GMApproved {
		return fmt.Errorf("GM Approval required")
	}
	if p.CharacterCreation && !p.GMApprovedCreationException {
		return fmt.Errorf("surgery is post-creation unless the GM explicitly approves an exception")
	}
	if p.Medicine < 0 || p.EquipmentRating < 0 {
		return fmt.Errorf("invalid Medicine or equipment rating")
	}
	if len(p.Negative) != 2 {
		return fmt.Errorf("exactly two negative options required")
	}
	if len(p.Positive) > p.Medicine || len(p.Positive) > p.EquipmentRating {
		return fmt.Errorf("positive options exceed Medicine or equipment rating")
	}
	seen := map[string]int{}
	for _, set := range []struct {
		names    []string
		positive bool
	}{{p.Negative, false}, {p.Positive, true}} {
		for _, name := range set.names {
			o, ok := lookup(name)
			if !ok || o.Positive != set.positive || !permitted(p, name) {
				return fmt.Errorf("option %q not permitted for this procedure", name)
			}
			seen[name]++
			// These printed limits are at least as restrictive as once in one procedure.
			// Previous operations are checked by the future persistence layer.
			if seen[name] > 1 && (name == "Sensitive" || name == "Nanosurgery" || name == "Improved Looks" || name == "Rugged") {
				return fmt.Errorf("option %q cannot be repeated in this procedure", name)
			}
		}
	}
	return nil
}

type Outcome struct {
	Succeeded       bool
	Negative        []string
	Positive        []string
	UnusedSuccesses int // may be used for time reduction, subject to procedure rules
	FinalThreshold  int
}

// ResolveList applies the procedural list to externally supplied actual test
// results. baseThreshold is the base target number of the Surgery Test, not
// a number computed here; highRoll is the highest open-ended die result.
// Does not mutate a character. Repair procedures require at least 3 successes.
func (p Plan) ResolveList(successes, highRoll, baseThreshold int) (Outcome, error) {
	if err := p.Validate(); err != nil {
		return Outcome{}, err
	}
	if successes < 0 || highRoll < 0 || baseThreshold < 2 {
		return Outcome{}, fmt.Errorf("invalid test results")
	}
	out := Outcome{FinalThreshold: baseThreshold}
	// Repair procedures explicitly require three successes (pp. 147–148).
	repair := p.Procedure == RepairCyberwareStress || p.Procedure == RepairCyberwareFailure || family(p.Procedure) == "therapeutic"
	if successes == 0 || (repair && successes < 3) {
		return out, nil
	}
	out.Succeeded = true
	if successes < 3 {
		out.Negative = append([]string(nil), p.Negative[successes-1:]...)
		return out, nil
	}
	remaining := successes - 3
	for _, name := range p.Positive {
		if remaining == 0 {
			break
		}
		o, _ := lookup(name)
		next := out.FinalThreshold + o.Threshold
		if highRoll < next {
			break
		}
		out.FinalThreshold = next
		out.Positive = append(out.Positive, name)
		remaining--
	}
	out.UnusedSuccesses = remaining
	return out, nil
}
