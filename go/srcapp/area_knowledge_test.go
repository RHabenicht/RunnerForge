package srcapp

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestAreaKnowledgeUsesChosenPlaceAndSurvivesSave(t *testing.T) {
	cat, err := LoadCatalogue()
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range cat.Search("", "skills", 1000) {
		if strings.HasPrefix(item.Name, "AK:") || strings.HasPrefix(item.Name, "Area Knowledge:") {
			t.Fatalf("preset Area Knowledge in selector: %s", item.Name)
		}
	}
	ch := NewCharacter()
	for _, input := range []string{"Greater New Orleans", "AK:Bourbon Street"} {
		skill, err := NewAreaKnowledgeSkill(input, 3)
		if err != nil || skill.Class() != "Knowledge" || skill.Link() != "Intelligence" {
			t.Fatalf("area %q: %+v, %v", input, skill, err)
		}
		ch.Skills = append(ch.Skills, skill)
	}
	if ch.Skills[0].Name != "Area Knowledge: Greater New Orleans" || ch.Skills[1].Name != "Area Knowledge: Bourbon Street" {
		t.Fatalf("chosen areas changed: %+v", ch.Skills)
	}
	path := filepath.Join(t.TempDir(), "areas.json")
	if err := SaveJSON(path, ch); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadJSON(path)
	if err != nil || len(loaded.Skills) != 2 || loaded.Skills[0].Name != ch.Skills[0].Name || loaded.Skills[1].Name != ch.Skills[1].Name {
		t.Fatalf("chosen areas lost: %+v, %v", loaded, err)
	}
	if (Rated{Name: "AK:Greater Seattle"}).Class() != "Knowledge" || (Rated{Name: "AK:Greater Seattle"}).Link() != "Intelligence" {
		t.Fatal("legacy Area Knowledge lost its linked attribute")
	}
	for _, invalid := range []string{"", "AK:", "Area Knowledge: ", "A\nB"} {
		if _, err := AreaKnowledgeName(invalid); err == nil {
			t.Errorf("empty or invalid area accepted: %q", invalid)
		}
	}
}
