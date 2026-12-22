package srcapp

import (
	"strings"
	"testing"
)

func TestCannonMartialArtsManeuversAndCosts(t *testing.T) {
	cat, err := LoadCatalogue()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Aikido", "Carromeleg", "Wildcat"} {
		found := false
		for _, item := range cat.Search(name, "skills", 30) {
			found = found || item.Name == name && item.Fields["page_reference"] != nil
		}
		if !found {
			t.Fatalf("book-listed style not searchable: %s", name)
		}
	}
	ch := NewCharacter()
	ch.CannonMartialArts = true
	skill := Rated{Name: "Wildcat", Rating: 4, Category: "Active", LinkedAttribute: "Strength", Maneuvers: []string{"Sweep"}}
	if err := ValidateMartialArtsSkill(skill, true); err != nil {
		t.Fatal(err)
	}
	if cost, ok := ch.SkillPointCost(skill); !ok || cost < 6 {
		t.Fatalf("maneuver points omitted: %d %v", cost, ok)
	}
	for _, invalid := range []Rated{
		{Name: "Wildcat", Rating: 4, Category: "Active", LinkedAttribute: "Strength"},
		{Name: "Wildcat", Rating: 4, Category: "Active", LinkedAttribute: "Strength", Maneuvers: []string{"Throw"}},
		{Name: "Karate", Rating: 4, Category: "Active", LinkedAttribute: "Strength", Maneuvers: []string{"Sweep"}, Specialization: "Punch"},
	} {
		if err := ValidateMartialArtsSkill(invalid, true); err == nil {
			t.Fatalf("accepted invalid art %+v", invalid)
		}
	}
	ch.Skills = []Rated{skill}
	if got := ch.SkillAllocation(); len(got.Issues) != 0 {
		t.Fatalf("valid art flagged: %+v", got)
	}
	ch.Career = true
	ch.Karma = 2
	if err := ch.LearnMartialManeuver(0, "Kick Attack"); err != nil || ch.Karma != 0 || len(ch.Skills[0].Maneuvers) != 2 {
		t.Fatalf("career maneuver: %+v, %v", ch, err)
	}
	if err := ch.LearnMartialManeuver(0, "Kick Attack"); err == nil {
		t.Fatal("duplicate career maneuver accepted")
	}
	ch.Skills[0].Rating = 3
	ch.Skills[0].Maneuvers = nil
	ch.Karma = 50
	if err := ch.AdvanceSkill(0, false); err == nil || !strings.Contains(err.Error(), "maneuver") {
		t.Fatalf("advanced without required maneuver: %v", err)
	}
}
